package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	// The failing call sits on line 2; the journal entry must carry the
	// definition name and the position inside the source.
	writeLogicLayerFile(t, project, "hook.lisp", "(defn readinessRule [id]\n  (+ 1 nil))\n")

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
	// The position is the interpreter-reported position of the
	// concatenated load stream; it stays raw because it does not
	// reliably map back to a source line.
	if !strings.HasPrefix(entry.Position, "__main:") {
		t.Fatalf("entry position = %q, want the raw interpreter position", entry.Position)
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
	report := service.ReloadLogic()
	if diags := report.Diagnostics; len(diags) != 0 {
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

func TestReloadLogicFailureKeepsEngineAndRuntimeDiagnostics(t *testing.T) {
	service, _ := newLogicTestService(t)
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	path := filepath.Join(project, "rules.lisp")
	writeLogicLayerFile(t, project, "rules.lisp", "(defn readinessRule [id] \"ready\")\n(defn failingHook [] (+ 1 nil))\n")
	if _, err := service.CallLogicHook("failingHook"); err == nil {
		t.Fatal("failingHook returned no error")
	}
	if _, err := service.CallLogicHook("readinessRule", logic.Str("TSK-1")); err != nil {
		t.Fatalf("readinessRule before the broken reload: %v", err)
	}

	writeLogicLayerFile(t, project, "rules.lisp", "(defn readinessRule [id]\n")
	report := service.ReloadLogic()
	if len(report.Diagnostics) != 2 || report.Diagnostics[0].Category != LogicDiagnosticLoad || report.Diagnostics[1].Category != LogicDiagnosticRuntime {
		t.Fatalf("diagnostics after the broken reload = %+v, want load and previous runtime entries", report.Diagnostics)
	}
	if len(report.Layers[2].Files) != 1 || report.Layers[2].Files[0] != "rules.lisp" || len(report.Layers[2].Definitions) != 2 {
		t.Fatalf("active layer after the broken reload = %+v, want the previous rules.lisp definitions", report.Layers[2])
	}
	value, err := service.CallLogicHook("readinessRule", logic.Str("TSK-1"))
	if err != nil {
		t.Fatalf("previous readinessRule after the broken reload: %v", err)
	}
	if state, ok := value.String(); !ok || state != "ready" {
		t.Fatalf("readinessRule = %s, want ready", value.StringForm())
	}

	if err := os.WriteFile(path, []byte("(defn readinessRule [id] \"ready\")\n(defn failingHook [] (+ 1 nil))\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	report = service.ReloadLogic()
	if len(report.Diagnostics) != 0 {
		t.Fatalf("diagnostics after the fixed reload = %+v, want load and runtime entries cleared", report.Diagnostics)
	}
}

func TestValidateLogicChecksActiveHookContracts(t *testing.T) {
	service, _ := newLogicTestService(t)
	if diagnostics := service.ValidateLogic(); len(diagnostics) != 0 {
		t.Fatalf("built-in validation diagnostics = %+v, want none", diagnostics)
	}

	for _, test := range []struct {
		name    string
		content string
	}{
		{name: "unexpected result", content: "(defn readinessRule [id] \"surprising\")\n"},
		{name: "wrong argument count", content: "(defn readinessRule [] \"ready\")\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			service, _ := newLogicTestService(t)
			project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
			writeLogicLayerFile(t, project, "rules.lisp", test.content)
			diagnostics := service.ValidateLogic()
			if len(diagnostics) == 0 {
				t.Fatal("invalid hook returned no diagnostics")
			}
			diagnostic := diagnostics[len(diagnostics)-1]
			if diagnostic.Layer != "project" || diagnostic.File != "rules.lisp" || diagnostic.Definition != "readinessRule" || diagnostic.Position == "" || diagnostic.Message == "" {
				t.Fatalf("hook validation diagnostic = %+v", diagnostic)
			}
			if journal := service.LogicDiagnostics(); len(journal) != 0 {
				t.Fatalf("validation changed the runtime journal: %+v", journal)
			}
		})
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

func TestSaveLogicSourceClearsDiagnosticsAfterExternalError(t *testing.T) {
	service, xdg := newLogicTestService(t)
	writeLogicLayerFile(t, filepath.Join(xdg, "tasking", "logic"), "mine.lisp", "(defn broken [])\n")
	diags := service.LogicDiagnostics()
	if len(diags) != 1 || diags[0].Category != LogicDiagnosticLoad || diags[0].Layer != "personal" || diags[0].File != "mine.lisp" {
		t.Fatalf("diagnostics = %v, want one load entry for mine.lisp", diags)
	}

	if _, err := service.SaveLogicSource(logic.LayerPersonal, "mine.lisp", "(defn fixed [] 1)\n", nil); err != nil {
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

func TestReloadLogicReportsLayersAndHookChanges(t *testing.T) {
	service, _ := newLogicTestService(t)
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "rules.lisp", "(defn readinessRule [id] \"ready\")\n(defn mine [id] 1)\n")

	report := service.ReloadLogic()
	if len(report.Layers) != 3 || report.Layers[0].Layer != "builtin" || report.Layers[1].Layer != "personal" || report.Layers[2].Layer != "project" {
		t.Fatalf("report layers = %+v, want builtin/personal/project", report.Layers)
	}
	if len(report.Layers[0].Files) == 0 || len(report.Layers[0].Definitions) == 0 {
		t.Fatalf("built-in layer report = %+v, want files and definitions", report.Layers[0])
	}
	if len(report.Layers[1].Files) != 0 {
		t.Fatalf("personal layer report = %+v, want no files", report.Layers[1])
	}
	if len(report.Layers[2].Files) != 1 || report.Layers[2].Files[0] != "rules.lisp" {
		t.Fatalf("project layer files = %+v, want rules.lisp", report.Layers[2].Files)
	}
	names := map[string]bool{}
	for _, definition := range report.Layers[2].Definitions {
		names[definition.Name] = true
	}
	if !names["readinessRule"] || !names["mine"] {
		t.Fatalf("project definitions = %v, want readinessRule and mine", names)
	}
	if len(report.Diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", report.Diagnostics)
	}
	// The lazy initial load already established the hook set, so the first
	// reload reports it as the unchanged before/after pair: the built-in
	// layer defines every hook.
	if len(report.HooksBefore) != len(logic.HookNames) || len(report.HooksAfter) != len(logic.HookNames) {
		t.Fatalf("hook change = %v -> %v, want the full manifest on both sides", report.HooksBefore, report.HooksAfter)
	}

	// The built-in layer defines every hook, so reloading edited layer
	// sources keeps the active hook set unchanged while the definitions and
	// files change.
	writeLogicLayerFile(t, project, "rules.lisp", "(defn mine [id] 1)\n")
	report = service.ReloadLogic()
	if len(report.Diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want none", report.Diagnostics)
	}
	if len(report.HooksAfter) != len(logic.HookNames) {
		t.Fatalf("hooks after reload = %v, want every hook of the manifest", report.HooksAfter)
	}
	if len(report.Layers[2].Definitions) != 1 || report.Layers[2].Definitions[0].Name != "mine" {
		t.Fatalf("project definitions after reload = %+v, want mine only", report.Layers[2].Definitions)
	}
}

func TestReloadLogicReportMarksBrokenFilesAsNotLoaded(t *testing.T) {
	service, _ := newLogicTestService(t)
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, project, "good.lisp", "(defn good [id] 1)\n")
	writeLogicLayerFile(t, project, "bad.lisp", "(defn bad [])\n")

	report := service.ReloadLogic()
	if len(report.Diagnostics) != 1 || report.Diagnostics[0].File != "bad.lisp" {
		t.Fatalf("diagnostics = %v, want one issue for bad.lisp", report.Diagnostics)
	}
	if len(report.Layers[2].Files) != 1 || report.Layers[2].Files[0] != "good.lisp" {
		t.Fatalf("project layer files = %+v, want only the loaded good.lisp", report.Layers[2].Files)
	}
	if len(report.Layers[2].Definitions) != 1 || report.Layers[2].Definitions[0].Name != "good" {
		t.Fatalf("project definitions = %+v, want good only", report.Layers[2].Definitions)
	}
}

// TestReloadLogicBoundedByExecutionLimits verifies the non-blocking
// contract of a reload: a source whose top-level evaluation never
// terminates burns the configured call timeout in the engine and the
// reload returns with a load issue; fixing the source and reloading makes
// the journal clean again — the application keeps working.
func TestReloadLogicBoundedByExecutionLimits(t *testing.T) {
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Values["logic"] = map[string]any{"limits": map[string]any{
		"call_timeout_ms":  500,
		"max_steps":        1000000,
		"max_depth":        1000,
		"max_memory_bytes": 64 << 20,
	}}
	service, err := OpenWithCommitter(root, nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	projectDir := filepath.Join(root, storage.ProjectDirName, storage.LogicDirName)
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Tail-recursive top-level call: only the call timeout can stop it.
	if err := os.WriteFile(filepath.Join(projectDir, "spin.lisp"), []byte("(defn spin [] (spin))\n(spin)\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	start := time.Now()
	report := service.ReloadLogic()
	elapsed := time.Since(start)
	if elapsed > 5*time.Second {
		t.Fatalf("reload with a stuck source took %v, want the 500 ms call timeout plus layer-loading overhead", elapsed)
	}
	found := false
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.File == "spin.lisp" && diagnostic.Message != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("diagnostics = %+v, want a spin.lisp load issue", report.Diagnostics)
	}

	// The application continues to work: fix the source and reload; the
	// journal is clean again and the definition is active.
	if err := os.WriteFile(filepath.Join(projectDir, "spin.lisp"), []byte("(defn spin [] 1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	report = service.ReloadLogic()
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.File == "spin.lisp" {
			t.Fatalf("spin.lisp still reported after the fix: %+v", diagnostic)
		}
	}
	if value, err := service.CallLogicHook("spin"); err != nil {
		t.Fatalf("CallLogicHook(spin): %v", err)
	} else if number, ok := value.Int(); !ok || number != 1 {
		t.Fatalf("spin = %s, want 1", value.StringForm())
	}
}
