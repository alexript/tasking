package gitcommit

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-billy/v5"
	"github.com/go-git/go-billy/v5/osfs"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/cache"
	gitconfig "github.com/go-git/go-git/v5/plumbing/format/config"
	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
	"github.com/go-git/go-git/v5/plumbing/object"
	gitstorage "github.com/go-git/go-git/v5/storage/filesystem"
	"github.com/go-git/go-git/v5/storage/filesystem/dotgit"
)

var (
	ErrNoWorktree   = errors.New("git worktree not found")
	ErrBareWorktree = errors.New("git repository is bare")
	ErrResourcePath = errors.New("resource path conflict")
	ErrIgnoredPath  = errors.New("resource path is ignored")
)

type PathStatus string

const (
	PathResolved PathStatus = "resolved"
	PathSkipped  PathStatus = "skipped"
	PathConflict PathStatus = "conflict"
)

type ResourcePathResult struct {
	Resource string
	Path     string
	Status   PathStatus
	Reason   string
}

type Worktree struct {
	Repository   *gogit.Repository
	Root         string
	ProjectRoot  string
	basePatterns []gitignore.Pattern
}

func DiscoverWorktree(projectRoot string) (*Worktree, error) {
	root, err := cleanProjectRoot(projectRoot)
	if err != nil {
		return nil, err
	}
	if looksBare(root) {
		return nil, fmt.Errorf("%w: %s", ErrBareWorktree, root)
	}
	repository, err := openRepository(root)
	if errors.Is(err, gogit.ErrRepositoryNotExists) {
		return nil, fmt.Errorf("%w from %s", ErrNoWorktree, root)
	}
	if err != nil {
		return nil, fmt.Errorf("open git worktree from %s: %w", root, err)
	}
	worktree, err := repository.Worktree()
	if errors.Is(err, gogit.ErrIsBareRepository) {
		return nil, fmt.Errorf("%w: %s", ErrBareWorktree, root)
	}
	if err != nil {
		return nil, fmt.Errorf("open git worktree: %w", err)
	}
	worktreeRoot, err := canonicalDirectory(worktree.Filesystem.Root())
	if err != nil {
		return nil, fmt.Errorf("resolve git worktree root: %w", err)
	}
	if !pathWithin(worktreeRoot, root) {
		return nil, fmt.Errorf("%w: project root %s is outside worktree %s", ErrResourcePath, root, worktreeRoot)
	}
	result := &Worktree{Repository: repository, Root: worktreeRoot, ProjectRoot: root}
	patterns, err := repositoryPatterns(repository)
	if err != nil {
		return nil, err
	}
	result.basePatterns = patterns
	return result, nil
}

func openRepository(root string) (*gogit.Repository, error) {
	repository, err := gogit.PlainOpenWithOptions(root, &gogit.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return nil, err
	}
	storage, ok := repository.Storer.(interface{ Filesystem() billy.Filesystem })
	if !ok {
		return repository, nil
	}
	commonDir, err := os.ReadFile(filepath.Join(storage.Filesystem().Root(), "commondir"))
	if errors.Is(err, os.ErrNotExist) {
		return repository, nil
	}
	if err != nil {
		return nil, err
	}
	if len(commonDir) == 0 {
		return repository, nil
	}
	commonRoot := strings.TrimSpace(string(commonDir))
	if !filepath.IsAbs(commonRoot) {
		commonRoot = filepath.Join(storage.Filesystem().Root(), commonRoot)
	}
	commonFilesystem := osfs.New(commonRoot)
	if _, err := commonFilesystem.Stat(""); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, gogit.ErrRepositoryIncomplete
		}
		return nil, err
	}
	repositoryFilesystem := dotgit.NewRepositoryFilesystem(storage.Filesystem(), commonFilesystem)
	repository.Storer = gitstorage.NewStorage(repositoryFilesystem, cache.NewObjectLRUDefault())
	return repository, nil
}

func (w *Worktree) ResolveResourcePaths(resources []string) []ResourcePathResult {
	results := make([]ResourcePathResult, len(resources))
	for i, resource := range resources {
		results[i] = w.ResolveResourcePath(resource)
	}
	return results
}

func (w *Worktree) ResolveResourcePath(resource string) ResourcePathResult {
	result := ResourcePathResult{Resource: resource, Status: PathConflict}
	if !validPath(resource) || containsGitDirectory(resource) {
		result.Reason = "path must be a clean slash-relative project path outside .git"
		return result
	}
	resolved, err := resolveResource(filepath.Join(w.ProjectRoot, filepath.FromSlash(resource)))
	if err != nil {
		result.Reason = fmt.Sprintf("resolve path: %v", err)
		return result
	}
	if !pathWithin(w.ProjectRoot, resolved) {
		result.Reason = "path escapes the project root through a symlink"
		return result
	}
	if !pathWithin(w.Root, resolved) {
		result.Reason = "path escapes the git worktree through a symlink"
		return result
	}
	relative, err := filepath.Rel(w.Root, resolved)
	if err != nil {
		result.Reason = err.Error()
		return result
	}
	result.Path = filepath.ToSlash(relative)
	if info, err := os.Stat(resolved); err == nil && info.IsDir() {
		result.Path = ""
		result.Reason = "resource path is a directory"
		return result
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		result.Path = ""
		result.Reason = fmt.Sprintf("inspect path: %v", err)
		return result
	}

	tracked, err := w.tracked(result.Path)
	if err != nil {
		result.Path = ""
		result.Reason = fmt.Sprintf("check tracked path: %v", err)
		return result
	}
	if !tracked {
		ignored, err := w.ignored(result.Path)
		if err != nil {
			result.Path = ""
			result.Reason = fmt.Sprintf("read ignore rules: %v", err)
			return result
		}
		if ignored {
			result.Status = PathSkipped
			result.Reason = ErrIgnoredPath.Error()
			return result
		}
	}
	result.Status = PathResolved
	return result
}

func (w *Worktree) tracked(name string) (bool, error) {
	head, err := w.Repository.Head()
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	commit, err := w.Repository.CommitObject(head.Hash())
	if err != nil {
		return false, err
	}
	tree, err := commit.Tree()
	if err != nil {
		return false, err
	}
	entry, err := tree.FindEntry(name)
	if errors.Is(err, object.ErrEntryNotFound) || errors.Is(err, object.ErrDirectoryNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return entry.Mode.IsFile(), nil
}

func (w *Worktree) ignored(name string) (bool, error) {
	parts := strings.Split(filepath.ToSlash(name), "/")
	patterns := append([]gitignore.Pattern(nil), w.basePatterns...)
	rootPatterns, err := readPatterns(filepath.Join(w.Root, ".gitignore"), nil)
	if err != nil {
		return false, err
	}
	patterns = append(patterns, rootPatterns...)
	for i := 0; i < len(parts)-1; i++ {
		directory := filepath.Join(w.Root, filepath.Join(parts[:i+1]...))
		domain := append([]string(nil), parts[:i+1]...)
		loaded, err := readPatterns(filepath.Join(directory, ".gitignore"), domain)
		if err != nil {
			return false, err
		}
		patterns = append(patterns, loaded...)
	}
	return gitignore.NewMatcher(patterns).Match(parts, false), nil
}

func repositoryPatterns(repository *gogit.Repository) ([]gitignore.Pattern, error) {
	system, err := configuredPatterns(filepath.Join(string(filepath.Separator), "etc", "gitconfig"))
	if err != nil {
		return nil, fmt.Errorf("load system ignore rules: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve user home for ignore rules: %w", err)
	}
	global, err := configuredPatterns(filepath.Join(home, ".gitconfig"))
	if err != nil {
		return nil, fmt.Errorf("load global ignore rules: %w", err)
	}
	patterns := append(system, global...)
	storage, ok := repository.Storer.(interface{ Filesystem() billy.Filesystem })
	if ok {
		info, err := readPatterns(filepath.Join(storage.Filesystem().Root(), "info", "exclude"), nil)
		if err != nil {
			return nil, fmt.Errorf("load repository ignore rules: %w", err)
		}
		patterns = append(patterns, info...)
	}
	return patterns, nil
}

func configuredPatterns(name string) ([]gitignore.Pattern, error) {
	content, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	configuration := gitconfig.New()
	if err := gitconfig.NewDecoder(bytes.NewReader(content)).Decode(configuration); err != nil {
		return nil, err
	}
	excludesFile := configuration.Section("core").Options.Get("excludesfile")
	if excludesFile == "" {
		return nil, nil
	}
	if excludesFile == "~" || strings.HasPrefix(excludesFile, "~/") || strings.HasPrefix(excludesFile, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		excludesFile = filepath.Join(home, strings.TrimLeft(excludesFile[1:], `/\`))
	} else if !filepath.IsAbs(excludesFile) {
		excludesFile = filepath.Join(filepath.Dir(name), excludesFile)
	}
	return readPatterns(excludesFile, nil)
}

func readPatterns(name string, domain []string) ([]gitignore.Pattern, error) {
	content, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var patterns []gitignore.Pattern
	scanner := bufio.NewScanner(bytes.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		patterns = append(patterns, gitignore.ParsePattern(line, domain))
	}
	return patterns, scanner.Err()
}

func resolveResource(name string) (string, error) {
	current := name
	var suffix string
	for {
		resolved, err := evalSymlinks(current)
		if err == nil {
			return filepath.Join(resolved, suffix), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if _, statErr := os.Lstat(current); statErr == nil || !errors.Is(statErr, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		suffix = filepath.Join(filepath.Base(current), suffix)
		current = parent
	}
}

func cleanProjectRoot(root string) (string, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve project root: %w", err)
	}
	resolved, err := canonicalDirectory(absolute)
	if err != nil {
		return "", fmt.Errorf("canonicalize project root %s: %w", absolute, err)
	}
	return resolved, nil
}

func canonicalDirectory(name string) (string, error) {
	info, err := os.Stat(name)
	if err != nil {
		return "", fmt.Errorf("stat directory %s: %w", name, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("path %s is not a directory", name)
	}
	resolved, err := evalSymlinks(name)
	if err != nil {
		return "", fmt.Errorf("resolve directory links %s: %w", name, err)
	}
	return filepath.Clean(resolved), nil
}

func pathWithin(root, name string) bool {
	relative, err := filepath.Rel(root, name)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func containsGitDirectory(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if part == ".git" {
			return true
		}
	}
	return false
}

func looksBare(root string) bool {
	for _, name := range []string{"HEAD", "objects", "refs"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			return false
		}
	}
	return true
}
