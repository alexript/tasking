package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
)

func IsolateCLIEnvironment(t *testing.T) {
	t.Helper()
	preserveGoCaches(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(home, "system"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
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

func preserveGoCaches(t *testing.T) {
	t.Helper()
	for _, variable := range []string{"GOCACHE", "GOMODCACHE"} {
		if os.Getenv(variable) != "" {
			continue
		}
		output, err := exec.Command("go", "env", variable).Output()
		if err != nil {
			t.Fatalf("go env %s: %v", variable, err)
		}
		t.Setenv(variable, strings.TrimSpace(string(output)))
	}
}
