package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsolateConfigEnvironmentRedirectsHomeAndXDG(t *testing.T) {
	origConfig := os.Getenv("XDG_CONFIG_HOME")
	IsolateConfigEnvironment(t)

	configHome := os.Getenv("XDG_CONFIG_HOME")
	stateHome := os.Getenv("XDG_STATE_HOME")
	home := os.Getenv("HOME")
	if configHome == origConfig || configHome == "" || stateHome == "" || home == "" {
		t.Fatalf("environment was not isolated: config=%q state=%q home=%q", configHome, stateHome, home)
	}
	for _, dir := range []string{configHome, stateHome, os.Getenv("XDG_CONFIG_DIRS")} {
		if !strings.HasPrefix(dir, home+string(filepath.Separator)) {
			t.Fatalf("dir %q is outside isolated HOME %q", dir, home)
		}
	}
	if os.Getenv("USERPROFILE") != home {
		t.Fatalf("USERPROFILE = %q, want %q", os.Getenv("USERPROFILE"), home)
	}
	if os.Getenv("GOCACHE") == "" || os.Getenv("GOMODCACHE") == "" {
		t.Fatalf("Go caches not preserved: GOCACHE=%q GOMODCACHE=%q", os.Getenv("GOCACHE"), os.Getenv("GOMODCACHE"))
	}
}
