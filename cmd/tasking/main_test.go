package main

import (
	"bytes"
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

func TestRunRejectsUnknownCommand(t *testing.T) {
	err := run(nil, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "TUI is not implemented") {
		t.Fatalf("unexpected error: %v", err)
	}
}
