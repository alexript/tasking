package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Initial paths are captured at package initialization, before any test can
// override HOME or XDG_CONFIG_HOME with t.Setenv.
var (
	initialUserConfigDir = userConfigDirectory()
	initialHomeDir, _    = os.UserHomeDir()
)

func guardUserConfigWriteInTests(path string) error {
	if !isTestProcess() {
		return nil
	}
	clean := filepath.Clean(path)
	realHomeConfig := ""
	if initialHomeDir != "" {
		realHomeConfig = filepath.Join(initialHomeDir, ".config")
	}
	if (initialUserConfigDir != "" && pathWithinDir(clean, initialUserConfigDir)) ||
		(realHomeConfig != "" && pathWithinDir(clean, realHomeConfig)) {
		return fmt.Errorf("refusing to write real user configuration %s from tests: isolate XDG_CONFIG_HOME and HOME (use testutil.IsolateConfigEnvironment)", path)
	}
	return nil
}

func isTestProcess() bool {
	return strings.HasSuffix(strings.TrimSuffix(os.Args[0], ".exe"), ".test")
}

func pathWithinDir(filePath, dir string) bool {
	rel, err := filepath.Rel(filepath.Clean(dir), filePath)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}
