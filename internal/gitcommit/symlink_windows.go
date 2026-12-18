//go:build windows

package gitcommit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func evalSymlinks(name string) (string, error) {
	resolved, err := filepath.EvalSymlinks(name)
	if err == nil || (!errors.Is(err, os.ErrNotExist) && !errors.Is(err, windows.ERROR_PATH_NOT_FOUND)) {
		return resolved, err
	}
	if _, statErr := os.Stat(name); statErr != nil {
		return "", err
	}
	resolved, finalErr := finalPath(name)
	if finalErr != nil {
		return "", fmt.Errorf("resolve final path %s: %w", name, finalErr)
	}
	return filepath.Clean(resolved), nil
}

func finalPath(name string) (string, error) {
	path, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return "", err
	}
	handle, err := windows.CreateFile(
		path, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0,
	)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(handle)
	size := uint32(windows.MAX_PATH)
	for {
		buffer := make([]uint16, size)
		length, err := windows.GetFinalPathNameByHandle(handle, &buffer[0], size, 0)
		if err != nil {
			return "", err
		}
		if length >= size {
			size = length + 1
			continue
		}
		resolved := windows.UTF16ToString(buffer[:length])
		if rest, ok := strings.CutPrefix(resolved, `\\?\UNC\`); ok {
			return `\\` + rest, nil
		}
		return strings.TrimPrefix(resolved, `\\?\`), nil
	}
}
