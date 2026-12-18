//go:build !windows

package gitcommit

import "path/filepath"

func evalSymlinks(name string) (string, error) {
	return filepath.EvalSymlinks(name)
}
