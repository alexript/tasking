//go:build !linux && !darwin && !windows

package storage

import (
	"fmt"
	"runtime"
)

func renameNoReplace(source, target string) error {
	return fmt.Errorf("atomic rename without replacement is not supported on %s", runtime.GOOS)
}
