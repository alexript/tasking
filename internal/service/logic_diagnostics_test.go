package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
)

func TestLogicDiagnosticsCleanLayersGiveEmptyJournal(t *testing.T) {
	service, _ := newLogicTestService(t)
	if diags := service.LogicDiagnostics(); len(diags) != 0 {
		t.Fatalf("diagnostics = %v, want empty journal", diags)
	}
}

func TestLogicDiagnosticsReportsBrokenProjectSource(t *testing.T) {
	service, _ := newLogicTestService(t)
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "broken.lisp", "(defn oops [])\n")

	diags := service.LogicDiagnostics()
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %v, want exactly one entry", diags)
	}
	entry := diags[0]
	if entry.Severity != LogicDiagnosticError || entry.Category != LogicDiagnosticLoad {
		t.Fatalf("entry severity/category = %q/%q, want error/load", entry.Severity, entry.Category)
	}
	if entry.Layer != "project" || entry.File != "broken.lisp" {
		t.Fatalf("entry layer/file = %q/%q, want project/broken.lisp", entry.Layer, entry.File)
	}
	if entry.Message == "" || entry.Definition != "" {
		t.Fatalf("entry message/definition = %q/%q, want a message and no definition", entry.Message, entry.Definition)
	}
}

func TestLogicDiagnosticsLoadEntriesFollowLoadOrder(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "a-personal.lisp", "(defn broken-a [])\n")
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "b-project.lisp", "(defn broken-b [])\n")

	diags := service.LogicDiagnostics()
	if len(diags) != 2 {
		t.Fatalf("diagnostics = %v, want two entries", diags)
	}
	if diags[0].Layer != "personal" || diags[0].File != "a-personal.lisp" {
		t.Fatalf("first entry = %+v, want personal a-personal.lisp", diags[0])
	}
	if diags[1].Layer != "project" || diags[1].File != "b-project.lisp" {
		t.Fatalf("second entry = %+v, want project b-project.lisp", diags[1])
	}
}

func TestLogicDiagnosticsUnreadablePersonalDirectory(t *testing.T) {
	service, xdg := newLogicTestService(t)
	personalPath := filepath.Join(xdg, "tasking", "logic")
	if err := os.MkdirAll(filepath.Dir(personalPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(personalPath, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	diags := service.LogicDiagnostics()
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %v, want exactly one entry", diags)
	}
	if diags[0].Category != LogicDiagnosticLoad || diags[0].Layer != "personal" || diags[0].File != "" {
		t.Fatalf("entry = %+v, want a load entry for the personal layer without a file", diags[0])
	}
}

func TestCallLogicHookReturnsValueWithoutJournalEntry(t *testing.T) {
	service, _ := newLogicTestService(t)
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "hook.lisp", "(defn myHook [id] (list id \"ok\"))\n")

	value, err := service.CallLogicHook("myHook", logic.Str("TSK-1"))
	if err != nil {
		t.Fatalf("CallLogicHook: %v", err)
	}
	items, ok := value.Strings()
	if !ok || len(items) != 2 || items[0] != "TSK-1" || items[1] != "ok" {
		t.Fatalf("hook value = %s, want (TSK-1 ok)", value.StringForm())
	}
	if diags := service.LogicDiagnostics(); len(diags) != 0 {
		t.Fatalf("diagnostics = %v, want empty journal", diags)
	}
}

func TestCallLogicHookRecordsRuntimeError(t *testing.T) {
	service, _ := newLogicTestService(t)
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "hook.lisp", "(defn readinessRule [id] (+ 1 nil))\n")

	if _, err := service.CallLogicHook("readinessRule", logic.Str("TSK-1")); err == nil {
		t.Fatal("CallLogicHook: expected a runtime error")
	}
	diags := service.LogicDiagnostics()
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %v, want exactly one entry", diags)
	}
	entry := diags[0]
	if entry.Severity != LogicDiagnosticError || entry.Category != LogicDiagnosticRuntime {
		t.Fatalf("entry severity/category = %q/%q, want error/runtime", entry.Severity, entry.Category)
	}
	if entry.Definition != "readinessRule" {
		t.Fatalf("entry definition = %q, want readinessRule", entry.Definition)
	}
	if entry.Message == "" {
		t.Fatal("entry message is empty")
	}
	if entry.Layer != "" || entry.File != "" {
		t.Fatalf("entry layer/file = %q/%q, want empty for a runtime entry", entry.Layer, entry.File)
	}
}

func TestCallLogicHookUndefinedFunctionStaysOutOfTheJournal(t *testing.T) {
	service, _ := newLogicTestService(t)
	if _, err := service.CallLogicHook("noSuchHook", logic.Str("TSK-1")); err == nil {
		t.Fatal("CallLogicHook: expected an error for an undefined function")
	}
	if diags := service.LogicDiagnostics(); len(diags) != 0 {
		t.Fatalf("diagnostics = %v, want empty journal", diags)
	}
}

func TestReloadLogicClearsRuntimeEntriesAndRefreshesLoadEntries(t *testing.T) {
	service, _ := newLogicTestService(t)
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "hook.lisp", "(defn readinessRule [id] (+ 1 nil))\n")

	if _, err := service.CallLogicHook("readinessRule", logic.Str("TSK-1")); err == nil {
		t.Fatal("CallLogicHook: expected a runtime error")
	}
	if diags := service.LogicDiagnostics(); len(diags) != 1 || diags[0].Category != LogicDiagnosticRuntime {
		t.Fatalf("diagnostics = %v, want one runtime entry", diags)
	}

	writeLogicLayerFile(t, project, "hook.lisp", "(defn readinessRule [id] \"ready\")\n")
	diags := service.ReloadLogic()
	if len(diags) != 0 {
		t.Fatalf("diagnostics after reload = %v, want empty journal", diags)
	}
	value, err := service.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if err != nil {
		t.Fatalf("CallLogicHook after reload: %v", err)
	}
	if state, ok := value.String(); !ok || state != "ready" {
		t.Fatalf("hook value = %s, want ready", value.StringForm())
	}
}

func TestCallLogicHookLimitBreachTaintsEngineUntilReload(t *testing.T) {
	service := newLogicTestServiceWithLimits(t, map[string]any{"max_steps": 50})
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "hook.lisp", "(defn readinessRule [id] (concat (readinessRule id) (list 1)))\n")

	if _, err := service.CallLogicHook("readinessRule", logic.Str("TSK-1")); err == nil || !strings.Contains(err.Error(), "step limit") {
		t.Fatalf("CallLogicHook error = %v, want a step-limit breach", err)
	}
	diags := service.LogicDiagnostics()
	if len(diags) != 1 || diags[0].Category != LogicDiagnosticRuntime || diags[0].Definition != "readinessRule" {
		t.Fatalf("diagnostics = %v, want one runtime entry for readinessRule", diags)
	}
	if _, err := service.CallLogicHook("readinessRule", logic.Str("TSK-1")); err == nil || !strings.Contains(err.Error(), "exhausted") {
		t.Fatalf("CallLogicHook on an exhausted engine = %v, want an exhaustion error", err)
	}
	if diags := service.LogicDiagnostics(); len(diags) != 1 {
		t.Fatalf("diagnostics = %v, want the exhaustion refusal left out of the journal", diags)
	}
	service.ReloadLogic()
	if diags := service.LogicDiagnostics(); len(diags) != 0 {
		t.Fatalf("diagnostics after reload = %v, want empty journal", diags)
	}
}

func TestLogicDiagnosticsRuntimeEntriesAreCapped(t *testing.T) {
	service, _ := newLogicTestService(t)
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "hook.lisp", "(defn failingHook [id] (+ 1 nil))\n")

	for i := 0; i < maxLogicRuntimeDiagnostics+50; i++ {
		if _, err := service.CallLogicHook("failingHook", logic.Str("TSK-1")); err == nil {
			t.Fatalf("CallLogicHook #%d: expected a runtime error", i)
		}
	}
	diags := service.LogicDiagnostics()
	if len(diags) != maxLogicRuntimeDiagnostics {
		t.Fatalf("diagnostics = %d entries, want the cap of %d", len(diags), maxLogicRuntimeDiagnostics)
	}
}

func TestSaveLogicSourceRefreshesDiagnostics(t *testing.T) {
	service, _ := newLogicTestService(t)
	if _, err := service.SaveLogicSource("mine.lisp", "(defn broken [])\n", nil); err != nil {
		t.Fatalf("SaveLogicSource: %v", err)
	}
	diags := service.LogicDiagnostics()
	if len(diags) != 1 || diags[0].Category != LogicDiagnosticLoad || diags[0].Layer != "personal" || diags[0].File != "mine.lisp" {
		t.Fatalf("diagnostics = %v, want one load entry for mine.lisp", diags)
	}

	if _, err := service.SaveLogicSource("mine.lisp", "(defn fixed [] 1)\n", nil); err != nil {
		t.Fatalf("SaveLogicSource: %v", err)
	}
	if diags := service.LogicDiagnostics(); len(diags) != 0 {
		t.Fatalf("diagnostics = %v, want empty journal after fixing the source", diags)
	}
}

func newLogicTestServiceWithLimits(t *testing.T, limits map[string]any) *Service {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	lines := []string{"schema_version: 1", "logic:", "  limits:"}
	for key, value := range limits {
		lines = append(lines, "    "+key+": "+fmt.Sprint(value))
	}
	configPath := filepath.Join(root, storage.ProjectDirName, storage.ConfigFileName)
	if err := os.WriteFile(configPath, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(config.LoadOptions{ProjectRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	service, err := OpenWithCommitter(root, nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	return service
}
