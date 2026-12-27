package gitcommit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/go-git/go-billy/v5"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/gofrs/flock"
)

var (
	ErrInvalidRequest      = errors.New("invalid git commit request")
	ErrHeadConflict        = errors.New("git HEAD changed during commit")
	ErrTreeVerification    = errors.New("git tree verification failed")
	ErrAuthorNotConfigured = errors.New("git author is not configured")
)

type Committer struct {
	repository *gogit.Repository
	lockPath   string
	author     domain.CommitSignature
	committer  domain.CommitSignature
	now        func() time.Time
	mu         sync.Mutex
}

type Options struct {
	Author    domain.CommitSignature
	Committer domain.CommitSignature
	Now       func() time.Time
}

func New(repository *gogit.Repository) (*Committer, error) {
	return NewWithOptions(repository, Options{})
}

func NewWithOptions(repository *gogit.Repository, options Options) (*Committer, error) {
	if repository == nil {
		return nil, fmt.Errorf("%w: nil repository", ErrInvalidRequest)
	}
	if _, err := repository.Worktree(); err != nil {
		return nil, fmt.Errorf("open git worktree: %w", err)
	}
	result := &Committer{repository: repository, author: options.Author, committer: options.Committer, now: options.Now}
	if result.now == nil {
		result.now = time.Now
	}
	if storage, ok := repository.Storer.(interface{ Filesystem() billy.Filesystem }); ok {
		result.lockPath = filepath.Join(storage.Filesystem().Root(), "tasking.lock")
	}
	return result, nil
}

func (c *Committer) Commit(ctx context.Context, request domain.CommitRequest) (domain.CommitResult, error) {
	if err := ctx.Err(); err != nil {
		return domain.CommitResult{}, err
	}
	if err := validateRequest(request); err != nil {
		return domain.CommitResult{}, err
	}
	unlock, err := c.lock(ctx)
	if err != nil {
		return domain.CommitResult{}, err
	}
	defer unlock()
	return c.commitLocked(request)
}

func (c *Committer) commitLocked(request domain.CommitRequest) (domain.CommitResult, error) {
	head, oldReference, target, err := c.head(request.ExpectedHead)
	if err != nil {
		return domain.CommitResult{}, err
	}
	baseTree := plumbing.ZeroHash
	var parents []plumbing.Hash
	if head != nil {
		commit, err := c.repository.CommitObject(head.Hash())
		if err != nil {
			return domain.CommitResult{}, fmt.Errorf("read HEAD commit: %w", err)
		}
		baseTree = commit.TreeHash
		parents = []plumbing.Hash{head.Hash()}
	}

	treeHash, err := c.applyChanges(baseTree, request.Changes)
	if err != nil {
		return domain.CommitResult{}, err
	}
	if err := c.verifyChanges(baseTree, treeHash, request.Changes); err != nil {
		return domain.CommitResult{}, err
	}
	paths := committedPaths(request.Changes)
	if head != nil && treeHash == baseTree {
		return domain.CommitResult{
			CommitHash: head.Hash().String(),
			TreeHash:   treeHash.String(),
			Message:    request.Message,
			Paths:      paths,
		}, nil
	}

	author, committer, err := c.signatures(request)
	if err != nil {
		return domain.CommitResult{}, err
	}
	commit := &object.Commit{
		Author:       signature(author),
		Committer:    signature(committer),
		Message:      request.Message,
		TreeHash:     treeHash,
		ParentHashes: parents,
	}
	commitHash, err := c.store(commit)
	if err != nil {
		return domain.CommitResult{}, fmt.Errorf("write git commit: %w", err)
	}
	currentHead, _, currentTarget, err := c.head("")
	if err != nil {
		return domain.CommitResult{}, err
	}
	if (head == nil) != (currentHead == nil) || target != currentTarget ||
		(head != nil && currentHead != nil && head.Hash() != currentHead.Hash()) {
		return domain.CommitResult{}, ErrHeadConflict
	}
	newReference := plumbing.NewHashReference(target, commitHash)
	if err := c.repository.Storer.CheckAndSetReference(newReference, oldReference); err != nil {
		return domain.CommitResult{}, fmt.Errorf("%w: %w", ErrHeadConflict, err)
	}
	return domain.CommitResult{
		CommitHash: commitHash.String(),
		TreeHash:   treeHash.String(),
		Message:    request.Message,
		Paths:      paths,
		Created:    true,
	}, nil
}

func (c *Committer) lock(ctx context.Context) (func(), error) {
	c.mu.Lock()
	if c.lockPath == "" {
		return c.mu.Unlock, nil
	}
	file := flock.New(c.lockPath)
	locked, err := file.TryLockContext(ctx, 10*time.Millisecond)
	if err != nil || !locked {
		c.mu.Unlock()
		if err != nil {
			return nil, fmt.Errorf("lock git repository: %w", err)
		}
		return nil, fmt.Errorf("lock git repository: %w", ctx.Err())
	}
	return func() {
		_ = file.Unlock()
		c.mu.Unlock()
	}, nil
}

func (c *Committer) head(expected string) (*plumbing.Reference, *plumbing.Reference, plumbing.ReferenceName, error) {
	headReference, err := c.repository.Reference(plumbing.HEAD, false)
	if err != nil {
		return nil, nil, "", fmt.Errorf("read git HEAD: %w", err)
	}
	if headReference.Type() == plumbing.HashReference {
		if expected != "" && expected != headReference.Hash().String() {
			return nil, nil, "", ErrHeadConflict
		}
		return headReference, headReference, plumbing.HEAD, nil
	}

	resolved, err := c.repository.Head()
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		if expected != "" {
			return nil, nil, "", ErrHeadConflict
		}
		return nil, nil, headReference.Target(), nil
	}
	if err != nil {
		return nil, nil, "", fmt.Errorf("resolve git HEAD: %w", err)
	}
	if expected != "" && expected != resolved.Hash().String() {
		return nil, nil, "", ErrHeadConflict
	}
	return resolved, resolved, resolved.Name(), nil
}

func (c *Committer) applyChanges(base plumbing.Hash, changes []domain.CommitChange) (plumbing.Hash, error) {
	grouped := make(map[string]domain.CommitChange, len(changes))
	for _, change := range changes {
		grouped[change.Path] = change
	}
	hash, err := c.writeTree(base, grouped)
	if err == nil && hash == plumbing.ZeroHash {
		return c.store(&object.Tree{})
	}
	return hash, err
}

func (c *Committer) writeTree(base plumbing.Hash, changes map[string]domain.CommitChange) (plumbing.Hash, error) {
	entries, err := c.baseTreeEntries(base)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	direct, nested := splitTreeChanges(changes)
	if err := c.applyDirectTreeChanges(entries, direct); err != nil {
		return plumbing.ZeroHash, err
	}
	if err := c.applyNestedTreeChanges(entries, direct, nested); err != nil {
		return plumbing.ZeroHash, err
	}
	return c.storeTreeEntries(entries)
}

// baseTreeEntries loads the entries of the base tree into a mutable map,
// treating a zero base as an empty tree.
func (c *Committer) baseTreeEntries(base plumbing.Hash) (map[string]object.TreeEntry, error) {
	entries := map[string]object.TreeEntry{}
	if base == plumbing.ZeroHash {
		return entries, nil
	}
	tree, err := object.GetTree(c.repository.Storer, base)
	if err != nil {
		return nil, fmt.Errorf("read git tree %s: %w", base, err)
	}
	for _, entry := range tree.Entries {
		entries[entry.Name] = entry
	}
	return entries, nil
}

// splitTreeChanges splits the changes by their first path segment into direct
// entries and changes nested under a child directory.
func splitTreeChanges(changes map[string]domain.CommitChange) (map[string]domain.CommitChange, map[string]map[string]domain.CommitChange) {
	direct := map[string]domain.CommitChange{}
	nested := map[string]map[string]domain.CommitChange{}
	for name, change := range changes {
		first, rest, hasRest := strings.Cut(name, "/")
		if !hasRest {
			direct[first] = change
			continue
		}
		if nested[first] == nil {
			nested[first] = map[string]domain.CommitChange{}
		}
		nested[first][rest] = change
	}
	return direct, nested
}

// applyDirectTreeChanges applies the direct changes: removals delete the
// entry, writes store the blob and replace the entry, and directory
// collisions are rejected.
func (c *Committer) applyDirectTreeChanges(entries map[string]object.TreeEntry, direct map[string]domain.CommitChange) error {
	for name, change := range direct {
		entry, exists := entries[name]
		if change.Remove {
			if exists && entry.Mode == filemode.Dir {
				return fmt.Errorf("%w: %s is a directory", ErrInvalidRequest, change.Path)
			}
			delete(entries, name)
			continue
		}
		if exists && entry.Mode == filemode.Dir {
			return fmt.Errorf("%w: %s replaces a directory", ErrInvalidRequest, change.Path)
		}
		hash, err := c.storeBlob(change.Content)
		if err != nil {
			return err
		}
		mode := filemode.Regular
		if change.Mode == domain.CommitFileModeExecutable {
			mode = filemode.Executable
		}
		entries[name] = object.TreeEntry{Name: name, Mode: mode, Hash: hash}
	}
	return nil
}

// applyNestedTreeChanges applies the changes nested under child directories,
// recursing into the child trees and removing directories left empty.
func (c *Committer) applyNestedTreeChanges(entries map[string]object.TreeEntry, direct map[string]domain.CommitChange, nested map[string]map[string]domain.CommitChange) error {
	for name, childChanges := range nested {
		if _, conflict := direct[name]; conflict {
			return fmt.Errorf("%w: file and directory conflict at %s", ErrInvalidRequest, name)
		}
		entry, exists := entries[name]
		if exists && entry.Mode != filemode.Dir {
			return fmt.Errorf("%w: %s is not a directory", ErrInvalidRequest, name)
		}
		childBase := plumbing.ZeroHash
		if exists {
			childBase = entry.Hash
		}
		childHash, err := c.writeTree(childBase, childChanges)
		if err != nil {
			return err
		}
		if childHash == plumbing.ZeroHash {
			delete(entries, name)
			continue
		}
		entries[name] = object.TreeEntry{Name: name, Mode: filemode.Dir, Hash: childHash}
	}
	return nil
}

// storeTreeEntries stores the remaining entries as a tree in deterministic
// order, returning a zero hash when the tree would be empty.
func (c *Committer) storeTreeEntries(entries map[string]object.TreeEntry) (plumbing.Hash, error) {
	if len(entries) == 0 {
		return plumbing.ZeroHash, nil
	}
	ordered := make([]object.TreeEntry, 0, len(entries))
	for _, entry := range entries {
		ordered = append(ordered, entry)
	}
	sort.Sort(object.TreeEntrySorter(ordered))
	return c.store(&object.Tree{Entries: ordered})
}

func (c *Committer) verifyChanges(baseHash, resultHash plumbing.Hash, changes []domain.CommitChange) error {
	base, err := c.treeEntries(baseHash)
	if err != nil {
		return err
	}
	result, err := c.treeEntries(resultHash)
	if err != nil {
		return err
	}
	allowed := make(map[string]struct{}, len(changes))
	for _, change := range changes {
		allowed[change.Path] = struct{}{}
	}
	for name, baseEntry := range base {
		resultEntry, exists := result[name]
		_, allowedChange := allowed[name]
		if (!exists || resultEntry != baseEntry) && !allowedChange {
			return fmt.Errorf("%w: unexpected change to %s", ErrTreeVerification, name)
		}
	}
	for name, resultEntry := range result {
		baseEntry, exists := base[name]
		_, allowedChange := allowed[name]
		if (!exists || resultEntry != baseEntry) && !allowedChange {
			return fmt.Errorf("%w: unexpected addition %s", ErrTreeVerification, name)
		}
	}
	for _, change := range changes {
		entry, exists := result[change.Path]
		if change.Remove {
			if exists {
				return fmt.Errorf("%w: removed path %s remains in tree", ErrTreeVerification, change.Path)
			}
			continue
		}
		if !exists {
			return fmt.Errorf("%w: path %s is missing", ErrTreeVerification, change.Path)
		}
		expectedMode := filemode.Regular
		if change.Mode == domain.CommitFileModeExecutable {
			expectedMode = filemode.Executable
		}
		if entry.Mode != expectedMode {
			return fmt.Errorf("%w: path %s has mode %s, expected %s", ErrTreeVerification, change.Path, entry.Mode, expectedMode)
		}
		blob, err := object.GetBlob(c.repository.Storer, entry.Hash)
		if err != nil {
			return fmt.Errorf("%w: read %s: %v", ErrTreeVerification, change.Path, err)
		}
		reader, err := blob.Reader()
		if err != nil {
			return fmt.Errorf("%w: open %s: %v", ErrTreeVerification, change.Path, err)
		}
		content, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		if readErr != nil || closeErr != nil {
			return fmt.Errorf("%w: read %s content", ErrTreeVerification, change.Path)
		}
		if !bytes.Equal(content, change.Content) {
			return fmt.Errorf("%w: path %s content differs", ErrTreeVerification, change.Path)
		}
	}
	return nil
}

func (c *Committer) treeEntries(hash plumbing.Hash) (map[string]object.TreeEntry, error) {
	result := map[string]object.TreeEntry{}
	if hash == plumbing.ZeroHash {
		return result, nil
	}
	tree, err := c.getTree(hash)
	if err != nil {
		return nil, fmt.Errorf("%w: read tree %s: %v", ErrTreeVerification, hash, err)
	}
	if err := c.collectTreeEntries(tree, "", result); err != nil {
		return nil, err
	}
	return result, nil
}

// getTree reads a tree, reindexing the object storage once when the object
// cannot be found: an external git process (gc, repack) may have moved
// objects into a pack that the long-running storer has not seen yet.
func (c *Committer) getTree(hash plumbing.Hash) (*object.Tree, error) {
	tree, err := object.GetTree(c.repository.Storer, hash)
	if err == nil {
		return tree, nil
	}
	reindex, ok := c.repository.Storer.(interface{ Reindex() })
	if !ok {
		return nil, err
	}
	reindex.Reindex()
	return object.GetTree(c.repository.Storer, hash)
}

func (c *Committer) collectTreeEntries(tree *object.Tree, prefix string, result map[string]object.TreeEntry) error {
	for _, entry := range tree.Entries {
		name := entry.Name
		if prefix != "" {
			name = prefix + "/" + entry.Name
		}
		if entry.Mode != filemode.Dir {
			result[name] = entry
			continue
		}
		child, err := c.getTree(entry.Hash)
		if err != nil {
			return fmt.Errorf("%w: read subtree %s: %v", ErrTreeVerification, name, err)
		}
		if err := c.collectTreeEntries(child, name, result); err != nil {
			return err
		}
	}
	return nil
}

type encodedObject interface {
	Encode(plumbing.EncodedObject) error
}

func (c *Committer) store(value encodedObject) (plumbing.Hash, error) {
	encoded := c.repository.Storer.NewEncodedObject()
	if err := value.Encode(encoded); err != nil {
		return plumbing.ZeroHash, err
	}
	return c.repository.Storer.SetEncodedObject(encoded)
}

func (c *Committer) storeBlob(content []byte) (plumbing.Hash, error) {
	encoded := c.repository.Storer.NewEncodedObject()
	encoded.SetType(plumbing.BlobObject)
	writer, err := encoded.Writer()
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("create git blob: %w", err)
	}
	if _, err := writer.Write(content); err != nil {
		_ = writer.Close()
		return plumbing.ZeroHash, fmt.Errorf("write git blob: %w", err)
	}
	if err := writer.Close(); err != nil {
		return plumbing.ZeroHash, fmt.Errorf("close git blob: %w", err)
	}
	hash, err := c.repository.Storer.SetEncodedObject(encoded)
	if err != nil {
		return plumbing.ZeroHash, fmt.Errorf("store git blob: %w", err)
	}
	return hash, nil
}

func validateRequest(request domain.CommitRequest) error {
	if strings.TrimSpace(request.Message) == "" || len(request.Changes) == 0 {
		return fmt.Errorf("%w: message and changes are required", ErrInvalidRequest)
	}
	seen := make(map[string]struct{}, len(request.Changes))
	for _, change := range request.Changes {
		if !validPath(change.Path) {
			return fmt.Errorf("%w: unsafe path %q", ErrInvalidRequest, change.Path)
		}
		if _, exists := seen[change.Path]; exists {
			return fmt.Errorf("%w: duplicate path %q", ErrInvalidRequest, change.Path)
		}
		seen[change.Path] = struct{}{}
		if !change.Remove && change.Mode != 0 && change.Mode != domain.CommitFileModeRegular && change.Mode != domain.CommitFileModeExecutable {
			return fmt.Errorf("%w: unsupported mode for %q", ErrInvalidRequest, change.Path)
		}
	}
	return nil
}

func validPath(name string) bool {
	return name != "" && !strings.HasPrefix(name, "/") && !strings.Contains(name, "\\") && path.Clean(name) == name && name != "." && name != ".." && !strings.HasPrefix(name, "../")
}

func committedPaths(changes []domain.CommitChange) []string {
	paths := make([]string, len(changes))
	for i, change := range changes {
		paths[i] = change.Path
	}
	sort.Strings(paths)
	return paths
}

func signature(value domain.CommitSignature) object.Signature {
	return object.Signature{Name: value.Name, Email: value.Email, When: value.When}
}

var _ domain.Committer = (*Committer)(nil)
