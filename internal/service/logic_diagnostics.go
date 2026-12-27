package service

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
)

// LogicDiagnosticSeverity ranks one diagnostics journal entry: an error
// breaks a load or an evaluation, a warning reports a problem that leaves
// the logic operational.
type LogicDiagnosticSeverity string

const (
	LogicDiagnosticError   LogicDiagnosticSeverity = "error"
	LogicDiagnosticWarning LogicDiagnosticSeverity = "warning"
)

// LogicDiagnosticCategory identifies when a journal entry was produced:
// while loading the layer sources or while executing a hook function.
type LogicDiagnosticCategory string

const (
	LogicDiagnosticLoad    LogicDiagnosticCategory = "load"
	LogicDiagnosticRuntime LogicDiagnosticCategory = "runtime"
)

// LogicDiagnostic is one entry of the unified logic diagnostics journal in
// the application service. Load entries carry the layer name ("builtin",
// "personal", or "project"), the source file, and the position reported
// while loading; runtime entries carry the hook definition name and the
// interpreter-reported position. Fields that do not apply to the entry
// category stay empty.
type LogicDiagnostic struct {
	Severity   LogicDiagnosticSeverity
	Category   LogicDiagnosticCategory
	Layer      string
	File       string
	Position   string
	Definition string
	Message    string
}

// maxLogicRuntimeDiagnostics caps the runtime entries kept in the journal so
// a repeatedly failing hook cannot grow it without bound; the newest entries
// survive.
const maxLogicRuntimeDiagnostics = 200

// LogicReloadReport is the user-facing summary of one layer reload: the
// diagnostics journal after the reload, the files and definitions loaded per
// layer, and the change of the active hook set.
type LogicReloadReport struct {
	Diagnostics []LogicDiagnostic
	Layers      []LogicLayerReport
	HooksBefore []string
	HooksAfter  []string
}

// LogicLayerReport lists the sources of one layer that the reload evaluated
// successfully, in load order, together with the top-level definitions the
// scanner found in them. Layers without sources yield empty slices.
type LogicLayerReport struct {
	Layer       string
	Files       []string
	Definitions []logic.Definition
}

type LogicValidationReport struct {
	Layer logic.Layer
	File  string
	Valid bool
	Issue *logic.LoadIssue
}

type LogicValidationError struct {
	Issue logic.LoadIssue
}

func (e *LogicValidationError) Error() string { return e.Issue.String() }

// ValidateLogicContent checks unsaved source text in an isolated interpreter.
func (s *Service) ValidateLogicContent(layer logic.Layer, name, content string) LogicValidationReport {
	report := LogicValidationReport{Layer: layer, File: name, Valid: true}
	engine := logic.NewWithLimits(s.configuredLogicLimits())
	if err := engine.Load(content); err != nil {
		report.Valid = false
		issue := logic.LoadIssue{Layer: layer, File: name, Message: err.Error()}
		var logicErr *logic.Error
		if errors.As(err, &logicErr) {
			issue.Position = logicErr.Position
			issue.Message = logicErr.Message
		}
		report.Issue = &issue
	}
	return report
}

// ValidateLogicSource checks one file in an isolated interpreter with the
// configured limits. Validation does not replace the active engine or journal.
func (s *Service) ValidateLogicSource(layer logic.Layer, name string) (LogicValidationReport, error) {
	source, err := s.ReadLogicSource(layer, name)
	if err != nil {
		return LogicValidationReport{}, err
	}
	return s.ValidateLogicContent(layer, name, source.Content), nil
}

// LogicDiagnostics returns the unified logic diagnostics journal: the load
// issues of the last reload in load order, followed by the runtime errors
// recorded since, in the order they occurred. TUI, CLI, and MCP read the
// same journal through this service, so every interface shows the same
// diagnostics.
func (s *Service) LogicDiagnostics() []LogicDiagnostic {
	s.logicMu.Lock()
	defer s.logicMu.Unlock()
	s.ensureLogicLocked()
	return s.journalLocked()
}

// ReloadLogic reloads the logic sources of all layers. A clean build replaces
// the engine and drops its runtime entries. A failed later build keeps the
// previous engine, loaded sources, and runtime entries while replacing the
// load issues with the new diagnostics. It returns a report for user feedback:
// the current journal, active files and definitions, and the hook set change.
func (s *Service) ReloadLogic() LogicReloadReport {
	s.logicMu.Lock()
	defer s.logicMu.Unlock()
	s.ensureLogicLocked()
	before := s.activeHooks
	s.reloadLogicLocked()
	return LogicReloadReport{
		Diagnostics: s.journalLocked(),
		Layers:      s.layerReportsLocked(),
		HooksBefore: append([]string(nil), before...),
		HooksAfter:  append([]string(nil), s.activeHooks...),
	}
}

// ValidateLogic reloads all layers and evaluates every active hook on a fixed
// entity snapshot, checking its result type and permitted values. The returned
// diagnostics are independent of the runtime journal.
func (s *Service) ValidateLogic() []LogicDiagnostic {
	s.logicMu.Lock()
	defer s.logicMu.Unlock()
	s.ensureLogicLocked()
	s.reloadLogicLocked()
	diagnostics := s.journalLocked()
	engine := s.reloader.Engine()
	logic.RegisterEntityPrimitives(engine, logic.HookValidationEntities())
	for _, point := range logic.HostHookPoints() {
		if !engine.HasFunction(point.Name) {
			continue
		}
		value, err := engine.Call(point.Name, logic.HookValidationArgs(point)...)
		if err == nil {
			err = logic.ValidateHookResult(point, value)
		}
		if err == nil {
			continue
		}
		diagnostic := LogicDiagnostic{
			Severity: LogicDiagnosticError, Category: LogicDiagnosticRuntime,
			Definition: point.Name, Message: err.Error(),
		}
		if origin, ok := s.LogicDefinitionByName(point.Name); ok {
			diagnostic.Layer = origin.Layer.String()
			diagnostic.File = origin.File
			diagnostic.Position = fmt.Sprintf("__main:%d", origin.Line)
		}
		var logicErr *logic.Error
		if errors.As(err, &logicErr) && logicErr.Position != "" {
			diagnostic.Position = logicErr.Position
		}
		diagnostics = append(diagnostics, diagnostic)
	}
	return diagnostics
}

// CallLogicHook evaluates a logic function defined by the loaded layers
// against a fresh snapshot of the current entities, passing typed arguments.
// Runtime failures — evaluation errors and execution-limit breaches — are
// recorded in the diagnostics journal with the definition name and the
// reported position, then returned to the caller. An engine exhausted by a
// limit breach refuses every call until ReloadLogic rebuilds it. Calling a
// function that no layer defines is a caller error: it returns an error
// without a journal entry, mirroring the hook fallback semantics.
//
// The call is bounded by the configured execution limits: a non-terminating
// evaluation returns after CallTimeout with a limit error. The bound caps
// the wait but the caller still blocks for it, so interface code must
// invoke the hook off the UI event loop, like LogicSourcesScreen.Reload
// does for the layer reload.
func (s *Service) CallLogicHook(function string, args ...logic.Value) (logic.Value, error) {
	entities := s.Entities()
	s.logicMu.Lock()
	defer s.logicMu.Unlock()
	s.ensureLogicLocked()
	engine := s.reloader.Engine()
	if engine.Tainted() {
		return logic.Value{}, errors.New("logic: engine is exhausted after an execution limit breach; reload the logic layers")
	}
	if !engine.HasFunction(function) {
		return logic.Value{}, fmt.Errorf("logic: undefined function %q", function)
	}
	logic.RegisterEntityPrimitives(engine, logic.DomainView(entities))
	value, err := engine.Call(function, args...)
	if err != nil {
		s.recordRuntimeDiagnosticLocked(function, err)
		return logic.Value{}, err
	}
	return value, nil
}

// ensureLogicLocked builds the layer reloader on first use. The layers are
// read lazily so opening a service never touches the logic directories, and
// tests that never ask for diagnostics stay isolated from the environment.
func (s *Service) ensureLogicLocked() {
	if s.reloader != nil {
		return
	}
	limits := s.configuredLogicLimits()
	s.reloader = logic.NewReloader(logic.SourcesOptions{
		PersonalDir: logic.DefaultPersonalDir(),
		ProjectDir:  filepath.Join(s.root, storage.ProjectDirName, storage.LogicDirName),
		Limits:      &limits,
	})
	s.runtimeDiags = nil
	s.activeHooks = logic.ActiveHooks(s.reloader.Loaded())
}

func (s *Service) configuredLogicLimits() logic.Limits {
	limits := logic.DefaultLimits()
	if s.config != nil {
		if configured, err := s.config.LogicLimits(); err == nil {
			limits = configured
		}
	}
	return limits
}

// reloadLogicLocked applies a clean build and drops runtime entries only
// when the active engine was actually replaced.
func (s *Service) reloadLogicLocked() {
	if s.reloader.Reload() {
		s.runtimeDiags = nil
		s.activeHooks = logic.ActiveHooks(s.reloader.Loaded())
	}
}

// layerReportsLocked summarizes the loaded sources per layer, from the
// built-in layer through the personal and project layers.
func (s *Service) layerReportsLocked() []LogicLayerReport {
	loaded := s.reloader.Loaded()
	reports := make([]LogicLayerReport, 0, 3)
	for _, layer := range []logic.Layer{logic.LayerBuiltin, logic.LayerPersonal, logic.LayerProject} {
		report := LogicLayerReport{Layer: layer.String(), Files: []string{}, Definitions: []logic.Definition{}}
		for _, source := range loaded {
			if source.Layer != layer {
				continue
			}
			report.Files = append(report.Files, source.Name)
			report.Definitions = append(report.Definitions, logic.ScanDefinitions(source.Content)...)
		}
		reports = append(reports, report)
	}
	return reports
}

// refreshLogicDiagnostics reloads the journal after a write to a layer
// directory so the diagnostics reflect the saved source. The reload is
// skipped when the journal was never requested: the next LogicDiagnostics
// builds a fresh reloader anyway.
func (s *Service) refreshLogicDiagnostics() {
	s.logicMu.Lock()
	defer s.logicMu.Unlock()
	if s.reloader == nil {
		return
	}
	s.reloadLogicLocked()
}

// journalLocked assembles the journal snapshot: load entries from the last
// reload, then the recorded runtime entries.
func (s *Service) journalLocked() []LogicDiagnostic {
	load := s.reloader.Issues()
	journal := make([]LogicDiagnostic, 0, len(load)+len(s.runtimeDiags))
	for _, issue := range load {
		journal = append(journal, LogicDiagnostic{
			Severity: LogicDiagnosticError,
			Category: LogicDiagnosticLoad,
			Layer:    issue.Layer.String(),
			File:     issue.File,
			Position: issue.Position,
			Message:  issue.Message,
		})
	}
	return append(journal, s.runtimeDiags...)
}

// recordRuntimeDiagnosticLocked appends one runtime entry, keeping the
// interpreter message and position when the error carries them. The
// position is the interpreter-reported position of the concatenated load
// stream ("__main:N") and is best-effort: it identifies the failing
// definition together with the entry's Definition field, but it does not
// always map back to a source line, so no layer or file is attached.
func (s *Service) recordRuntimeDiagnosticLocked(function string, err error) {
	entry := LogicDiagnostic{
		Severity:   LogicDiagnosticError,
		Category:   LogicDiagnosticRuntime,
		Definition: function,
		Message:    err.Error(),
	}
	var logicErr *logic.Error
	if errors.As(err, &logicErr) {
		entry.Message = logicErr.Message
		entry.Position = logicErr.Position
	}
	s.runtimeDiags = append(s.runtimeDiags, entry)
	if len(s.runtimeDiags) > maxLogicRuntimeDiagnostics {
		s.runtimeDiags = append([]LogicDiagnostic(nil), s.runtimeDiags[len(s.runtimeDiags)-maxLogicRuntimeDiagnostics:]...)
	}
}
