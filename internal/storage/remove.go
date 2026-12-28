package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// RemoveFileAtomic removes one directory entry and synchronizes the parent
// directory on platforms where directory sync is supported.
func RemoveFileAtomic(path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return syncParentDirectory(path)
}

func syncParentDirectory(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	directory, err := os.Open(filepath.Dir(path))
	if err != nil {
		return nil
	}
	err = directory.Sync()
	closeErr := directory.Close()
	if err != nil {
		return fmt.Errorf("sync parent directory: %w", err)
	}
	return closeErr
}
