package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func Initialize(projectRoot string) (bool, error) {
	absolute, err := filepath.Abs(projectRoot)
	if err != nil {
		return false, fmt.Errorf("resolve path %q: %w", projectRoot, err)
	}
	if err := os.MkdirAll(absolute, 0o755); err != nil {
		return false, fmt.Errorf("create project directory %q: %w", projectRoot, err)
	}
	root, err := cleanDirectory(absolute)
	if err != nil {
		return false, err
	}
	entities := filepath.Join(root, ".tasking", "entities")
	if err := os.MkdirAll(entities, 0o755); err != nil {
		return false, fmt.Errorf("initialize entities directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".tasking", "documents"), 0o755); err != nil {
		return false, fmt.Errorf("initialize documents directory: %w", err)
	}
	path := filepath.Join(root, ".tasking", "config.yaml")
	_, err = os.Stat(path)
	exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	if exists {
		return false, nil
	}
	written, err := WriteFileAtomic(path, []byte("schema_version: 1\n"), nil)
	if err != nil {
		return false, err
	}
	return written, nil
}
