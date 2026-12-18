package ux

import (
	"os"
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
	data, err := os.ReadFile(paths.ReportMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	legacy := withoutFingerprintMarkers(data)
	if string(legacy) == string(data) {
		t.Fatal("test report has no fingerprint marker")
	}
	if err := os.WriteFile(paths.ReportMarkdown, legacy, 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load(report.ID)
	if err != nil || loaded.Findings[0].Fingerprint != report.Findings[0].Fingerprint {
		t.Fatalf("legacy report = %#v, %v", loaded, err)
	}
}
