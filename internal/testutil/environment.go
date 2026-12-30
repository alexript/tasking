package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
)

// IsolateConfigEnvironment redirects HOME and XDG config/state directories to
// temporary directories for tests that load or save configuration or XDG
// state, without changing locale or spawning per-test go env subprocesses.
func IsolateConfigEnvironment(t *testing.T) {
	t.Helper()
	preserveGoCaches(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(home, "system"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
}

func IsolateCLIEnvironment(t *testing.T) {
	t.Helper()
	IsolateConfigEnvironment(t)
	t.Setenv("LC_ALL", l10n.DefaultLocale)
	t.Setenv("LC_MESSAGES", l10n.DefaultLocale)
	t.Setenv("LANG", l10n.DefaultLocale)
	previousLocale := l10n.Locale()
	if err := l10n.SetLocale(l10n.DefaultLocale); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := l10n.SetLocale(previousLocale); err != nil {
			t.Errorf("restore locale: %v", err)
		}
	})
}

var (
	goCachesOnce sync.Once
	goCaches     map[string]string
	goCachesErr  error
)

func preserveGoCaches(t *testing.T) {
	t.Helper()
	goCachesOnce.Do(func() {
		goCaches = make(map[string]string, 2)
		for _, variable := range []string{"GOCACHE", "GOMODCACHE"} {
			if value := os.Getenv(variable); value != "" {
				goCaches[variable] = value
				continue
			}
			output, err := exec.Command("go", "env", variable).Output()
			if err != nil {
				goCachesErr = err
				return
			}
			goCaches[variable] = strings.TrimSpace(string(output))
		}
	})
	if goCachesErr != nil {
		t.Fatalf("go env: %v", goCachesErr)
	}
	for _, variable := range []string{"GOCACHE", "GOMODCACHE"} {
		if value := goCaches[variable]; value != "" {
			t.Setenv(variable, value)
		}
	}
}
