package config

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
)

func TestLogicLimitsDefaults(t *testing.T) {
	limits, err := Default().LogicLimits()
	if err != nil {
		t.Fatal(err)
	}
	defaults := logic.DefaultLimits()
	if limits != defaults {
		t.Fatalf("LogicLimits = %+v, want defaults %+v", limits, defaults)
	}
}

func TestLogicLimitsLayerOverride(t *testing.T) {
	root := t.TempDir()
	setConfigEnvironment(t, root)
	projectRoot := filepath.Join(root, "project")
	writeConfig(t, filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName), map[string]any{
		"schema_version": 1,
		"logic": map[string]any{
			"limits": map[string]any{
				"call_timeout_ms":  500,
				"max_steps":        2000,
				"max_depth":        25,
				"max_memory_bytes": 1048576,
			},
		},
	})
	loaded, err := Load(LoadOptions{ProjectRoot: projectRoot})
	if err != nil {
		t.Fatal(err)
	}
	limits, err := loaded.LogicLimits()
	if err != nil {
		t.Fatal(err)
	}
	want := logic.Limits{
		CallTimeout:    500 * time.Millisecond,
		MaxSteps:       2000,
		MaxDepth:       25,
		MaxMemoryBytes: 1 << 20,
	}
	if limits != want {
		t.Fatalf("LogicLimits = %+v, want %+v", limits, want)
	}
	if source := loaded.Source("logic.limits.max_steps"); source != "project" {
		t.Fatalf("logic.limits.max_steps source = %q, want project", source)
	}
}

func TestLogicLimitsZeroDisables(t *testing.T) {
	loaded, err := Load(LoadOptions{CLI: map[string]any{
		"logic": map[string]any{"limits": map[string]any{
			"call_timeout_ms": 0, "max_steps": 0, "max_depth": 0, "max_memory_bytes": 0,
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	limits, err := loaded.LogicLimits()
	if err != nil {
		t.Fatal(err)
	}
	if limits != (logic.Limits{}) {
		t.Fatalf("LogicLimits = %+v, want all limits disabled", limits)
	}
}

func TestLogicLimitsRejectNegativeValues(t *testing.T) {
	cases := map[string]any{
		"call_timeout_ms":  -1,
		"max_steps":        -1,
		"max_depth":        -1,
		"max_memory_bytes": -1,
	}
	for key, value := range cases {
		_, err := Load(LoadOptions{CLI: map[string]any{
			"logic": map[string]any{"limits": map[string]any{key: value}},
		}})
		if err == nil {
			t.Fatalf("Load with negative logic.limits.%s: expected an error", key)
		}
	}
}

func TestLogicLimitsRejectsNonIntegerValues(t *testing.T) {
	_, err := Load(LoadOptions{CLI: map[string]any{
		"logic": map[string]any{"limits": map[string]any{"max_steps": "plenty"}},
	}})
	if err == nil {
		t.Fatal("Load with non-integer max_steps: expected an error")
	}
}

func TestSaveRejectsInvalidLogicLimits(t *testing.T) {
	root := t.TempDir()
	if _, err := Save(ScopeProject, root, map[string]any{
		"logic": map[string]any{"limits": map[string]any{"max_depth": -5}},
	}); err == nil {
		t.Fatal("Save with negative logic.limits.max_depth: expected an error")
	}
}
