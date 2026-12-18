package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/storage"
)

func restoreEnglishLocale(t *testing.T) {
	t.Helper()
	t.Setenv("LC_ALL", "en-US")
	t.Cleanup(func() { _ = l10n.SetLocale(l10n.DefaultLocale) })
}

func TestLocalizedHelpAndVersion(t *testing.T) {
	restoreEnglishLocale(t)
	for _, arguments := range [][]string{{"--locale", "ru_RU.UTF-8", "--help"}, {"version", "--locale=ru-RU"}} {
		var output bytes.Buffer
		if err := run(arguments, &output); err != nil {
			t.Fatal(err)
		}
		wanted := "Использование:"
		if arguments[0] == "version" {
			wanted = "схема хранилища 1"
		}
		if !strings.Contains(output.String(), wanted) || !strings.Contains(output.String(), "--locale") && arguments[0] != "version" {
			t.Fatalf("run(%v) output = %q", arguments, output.String())
		}
	}
}

func TestHelpUsesProjectLocaleAndCLIOverridesIt(t *testing.T) {
	restoreEnglishLocale(t)
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".tasking", "config.yaml")
	if err := os.WriteFile(path, []byte("schema_version: 1\nlocale: ru_RU.UTF-8\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := run([]string{"--root", root, "--help"}, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Использование:") {
		t.Fatalf("project-localized help = %q", output.String())
	}
	output.Reset()
	if err := run([]string{"--root", root, "--locale", "fr-CA", "--help"}, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Utilisation") {
		t.Fatalf("CLI-localized help = %q", output.String())
	}
}

func TestExplicitUnsupportedLocaleReturnsError(t *testing.T) {
	restoreEnglishLocale(t)
	var output, stderr bytes.Buffer
	if code := execute([]string{"--locale", "unsupported", "version"}, &output, &stderr); code != 1 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "unsupported locale") || !strings.Contains(stderr.String(), "unsupported") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
