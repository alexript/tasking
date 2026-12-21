package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alexript/tasking/internal/domain"
)

type ManagedResourceWrite struct {
	Path            string
	Content         []byte
	ExpectedVersion *Version
}

func WriteManagedResourceBatch(projectRoot string, writes []ManagedResourceWrite) ([]ResourceChange, error) {
	paths := make([]string, len(writes))
	versions := make([]Version, len(writes))
	seen := make(map[string]struct{}, len(writes))
	var conflicts []*ResourceConflict
	for index, write := range writes {
		path, err := managedResourcePath(projectRoot, write.Path)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[path]; exists {
			return nil, fmt.Errorf("duplicate managed resource path %q", write.Path)
		}
		seen[path] = struct{}{}
		version, err := FileVersion(path)
		if err != nil {
			return nil, err
		}
		if write.ExpectedVersion != nil && version != *write.ExpectedVersion {
			conflicts = append(conflicts, newResourceConflict(path, *write.ExpectedVersion))
			continue
		}
		paths[index] = path
		versions[index] = version
	}
	if len(conflicts) == 1 {
		return nil, conflicts[0]
	}
	if len(conflicts) > 1 {
		return nil, &ResourceConflicts{Conflicts: conflicts}
	}

	written := false
	for index, write := range writes {
		_, change, err := WriteResourceAtomic(projectRoot, paths[index], write.Content, write.ExpectedVersion)
		if err != nil {
			return nil, err
		}
		written = written || change
	}
	if !written {
		return nil, nil
	}
	changes := make([]ResourceChange, 0, len(writes))
	for index, write := range writes {
		relative, err := filepath.Rel(projectRoot, paths[index])
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(paths[index])
		if err != nil {
			return nil, err
		}
		mode := domain.CommitFileModeRegular
		if info.Mode().Perm()&0o100 != 0 {
			mode = domain.CommitFileModeExecutable
		}
		kind := ChangeModified
		if !versions[index].Exists {
			kind = ChangeAdded
		}
		changes = append(changes, ResourceChange{
			Path: filepath.ToSlash(relative), Kind: kind, Content: append([]byte(nil), write.Content...), Mode: mode,
		})
	}
	return changes, nil
}

type ResourceConflicts struct {
	Conflicts []*ResourceConflict
}

func (e *ResourceConflicts) Error() string {
	paths := make([]string, len(e.Conflicts))
	for index, conflict := range e.Conflicts {
		paths[index] = conflict.Path
	}
	return fmt.Sprintf("file version conflict for %d resources: %s", len(e.Conflicts), strings.Join(paths, ", "))
}

func (e *ResourceConflicts) Unwrap() []error {
	list := make([]error, len(e.Conflicts))
	for index, conflict := range e.Conflicts {
		list[index] = conflict
	}
	return list
}

func managedResourcePath(projectRoot, name string) (string, error) {
	root, err := filepath.Abs(projectRoot)
	if err != nil {
		return "", fmt.Errorf("resolve project root: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return "", fmt.Errorf("inspect project root: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("project root %s is not a directory", root)
	}
	path, err := filepath.Abs(name)
	if err != nil {
		return "", fmt.Errorf("resolve managed resource path: %w", err)
	}
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("resource path %s is outside project %s", name, projectRoot)
	}
	current := root
	parts := strings.Split(relative, string(filepath.Separator))
	for index, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("inspect managed resource path %s: %w", current, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("managed resource path %s contains a symlink", current)
		}
		if index < len(parts)-1 && !info.IsDir() {
			return "", fmt.Errorf("managed resource parent %s is not a directory", current)
		}
	}
	return path, nil
}

func ResolveManagedResourcePath(projectRoot, name string) (string, error) {
	return managedResourcePath(projectRoot, name)
}
