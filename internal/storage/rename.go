package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// RenameFileAtomic atomically renames a file within one directory without
// replacing an existing target.
func RenameFileAtomic(source, target string) error {
	if source == target {
		return fmt.Errorf("rename %s: source and target are the same", source)
	}
	if filepath.Dir(source) != filepath.Dir(target) {
		return fmt.Errorf("rename %s to %s: paths are in different directories", source, target)
	}
	if err := renameWithRetry(source, target, runtime.GOOS == "windows", renameNoReplace, time.Sleep); err != nil {
		if errors.Is(err, os.ErrExist) {
			return newResourceConflict(target, Version{})
		}
		return fmt.Errorf("rename %s to %s: %w", source, target, err)
	}
	if runtime.GOOS != "windows" {
		if directory, err := os.Open(filepath.Dir(target)); err == nil {
			err = directory.Sync()
			closeErr := directory.Close()
			if err != nil {
				return fmt.Errorf("sync parent directory: %w", err)
			}
			if closeErr != nil {
				return closeErr
			}
		}
	}
	return nil
}
