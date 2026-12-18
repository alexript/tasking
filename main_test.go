package main

import (
	"os/exec"
	"testing"
)

func TestRootVersionCommand(t *testing.T) {
	output, err := exec.Command("go", "run", ".", "version").CombinedOutput()
	if err != nil || string(output) != "tasking dev (storage schema 1)\n" {
		t.Fatalf("root version output = %q, error = %v", output, err)
	}
}
