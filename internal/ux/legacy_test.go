package ux

import (
	"os"
	"strings"
	"testing"
)

func TestStoreLoadsMarkdownWithoutFingerprintMarkers(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	report := storeTestReport()
	report.Findings[0].Fingerprint = FingerprintFinding(report.Findings[0])
	store := NewStore(t.TempDir())
	paths, err := store.Save(report)
	if err != nil {
		t.Fatal(err)
	}
	markdown := archiveEntries(t, paths.Archive)["report.md"]
	legacy := withoutFingerprintMarkers(markdown)
	if string(legacy) == string(markdown) {
		t.Fatal("test report has no fingerprint marker")
	}
	if strings.Contains(string(legacy), "<!-- tasking-ux:fingerprint=") {
		t.Fatal("legacy markdown unexpectedly keeps fingerprint markers")
	}
	rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
		files["report.md"] = legacy
	})
	if _, err := os.Stat(paths.Archive); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(report.ID)
	if err != nil || loaded.Findings[0].Fingerprint != report.Findings[0].Fingerprint {
		t.Fatalf("legacy report = %#v, %v", loaded, err)
	}
}
