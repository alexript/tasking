package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var output bytes.Buffer
	if err := run([]string{"--root", t.TempDir(), "version"}, &output); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "tasking dev (storage schema 1)\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestRunTUIRequiresInitializedProject(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := run([]string{"--root", root}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "tasking init") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInitDoctorAndExitCodes(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "init"}, &output, &stderr); code != 0 {
		t.Fatalf("init code = %d, stderr = %s", code, &stderr)
	}
	configPath := filepath.Join(root, ".tasking", "config.yaml")
	if err := os.WriteFile(configPath, []byte("schema_version: 1\ntheme: project\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if code := execute([]string{"--root", root, "init"}, &output, &stderr); code != 0 {
		t.Fatalf("second init code = %d", code)
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "theme: project") {
		t.Fatal("second init overwrote configuration")
	}

	output.Reset()
	if code := execute([]string{"--root", root, "doctor"}, &output, &stderr); code != 0 {
		t.Fatalf("doctor code = %d, stderr = %s", code, &stderr)
	}
	var report doctorReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if !report.Valid || report.Root != root {
		t.Fatalf("report = %#v", report)
	}

	broken := filepath.Join(root, ".tasking", "entities", "broken.md")
	if err := os.WriteFile(broken, []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	stderr.Reset()
	if code := execute([]string{"--root", root, "doctor"}, &output, &stderr); code != 1 {
		t.Fatalf("invalid doctor code = %d", code)
	}
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Valid || len(report.Issues) == 0 || report.Issues[0].Code != "parse" {
		t.Fatalf("report = %#v", report)
	}
}

func TestDoctorUninitializedIsStructured(t *testing.T) {
	root := t.TempDir()
	var output, stderr bytes.Buffer
	if code := execute([]string{"--root", root, "doctor"}, &output, &stderr); code != 1 {
		t.Fatalf("code = %d", code)
	}
	var report doctorReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Valid || len(report.Issues) != 1 || report.Issues[0].Code != "not_initialized" {
		t.Fatalf("report = %#v", report)
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	root := t.TempDir()
	err := run([]string{"--root", root, "unknown"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("unexpected error: %v", err)
	}
}
