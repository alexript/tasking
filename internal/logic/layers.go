package logic

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Layer identifies a logic source layer. Layers load from lowest to highest
// priority: built-in sources ship inside the binary, personal sources live in
// the user's XDG config directory, and project sources live in .tasking/logic
// and are versioned with the project. A definition name provided by a higher
// layer overrides the same name from a lower layer.
type Layer int

const (
	LayerBuiltin Layer = iota
	LayerPersonal
	LayerProject
)

// String returns the stable layer name used in diagnostics.
func (l Layer) String() string {
	switch l {
	case LayerBuiltin:
		return "builtin"
	case LayerPersonal:
		return "personal"
	case LayerProject:
		return "project"
	}
	return fmt.Sprintf("layer(%d)", int(l))
}

// LayeredSource is one logic source together with the layer it came from.
type LayeredSource struct {
	Layer   Layer
	Name    string
	Content string
}

// SourcesOptions locates the personal and project logic source directories.
// An empty directory disables the layer. Limits overrides the engine
// execution limits; nil keeps DefaultLimits.
type SourcesOptions struct {
	PersonalDir string
	ProjectDir  string
	Limits      *Limits
}

// DefaultPersonalDir returns the personal logic source directory:
// $XDG_CONFIG_HOME/tasking/logic, or ~/.config/tasking/logic when
// XDG_CONFIG_HOME is unset.
func DefaultPersonalDir() string {
	if value := os.Getenv("XDG_CONFIG_HOME"); value != "" {
		return filepath.Join(value, "tasking", "logic")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "tasking", "logic")
	}
	return filepath.Join(home, ".config", "tasking", "logic")
}

// LoadSources collects the logic sources of all layers in deterministic
// order: files sorted by name within each layer, layers from lowest to
// highest priority. Missing layer directories contribute no sources. A
// directory that cannot be read aborts the load with an error; use
// LoadWithDiagnostics to skip unreadable directories instead.
func LoadSources(options SourcesOptions) ([]LayeredSource, error) {
	sources, issues := loadSources(options)
	if len(issues) > 0 {
		return nil, errors.New(issues[0].Message)
	}
	return sources, nil
}

// loadSources collects the logic sources of all layers, reporting unreadable
// directories as issues instead of aborting.
func loadSources(options SourcesOptions) ([]LayeredSource, []LoadIssue) {
	sources := []LayeredSource{}
	for _, source := range BuiltinSources() {
		sources = append(sources, LayeredSource{Layer: LayerBuiltin, Name: source.Name, Content: source.Content})
	}
	var issues []LoadIssue
	for _, layerDir := range []struct {
		layer Layer
		path  string
	}{
		{LayerPersonal, options.PersonalDir},
		{LayerProject, options.ProjectDir},
	} {
		layerSources, layerIssues := readLayerDirectory(layerDir.layer, layerDir.path)
		issues = append(issues, layerIssues...)
		sources = append(sources, layerSources...)
	}
	return sources, issues
}

// ListSources collects the logic sources of all layers together with the
// load issues, without building an engine. Sources are in load order:
// layers from lowest to highest priority, files sorted by name within each
// layer. Call it for read-only listings; use LoadWithDiagnostics when the
// definitions must also be evaluated.
func ListSources(options SourcesOptions) ([]LayeredSource, []LoadIssue) {
	return loadSources(options)
}

// readLayerDirectory lists the .lisp files of one layer. os.ReadDir returns
// entries sorted by name, which keeps the load order deterministic.
func readLayerDirectory(layer Layer, directory string) ([]LayeredSource, []LoadIssue) {
	if directory == "" {
		return nil, nil
	}
	info, err := os.Stat(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []LoadIssue{{Layer: layer, Message: fmt.Sprintf("read %s logic directory: %v", layer, err)}}
	}
	if !info.IsDir() {
		return nil, []LoadIssue{{Layer: layer, Message: fmt.Sprintf("read %s logic directory: %s is not a directory", layer, directory)}}
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, []LoadIssue{{Layer: layer, Message: fmt.Sprintf("read %s logic directory: %v", layer, err)}}
	}
	var sources []LayeredSource
	var issues []LoadIssue
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".lisp") {
			continue
		}
		data, err := readSourceFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			issues = append(issues, LoadIssue{Layer: layer, File: entry.Name(), Message: fmt.Sprintf("read %s logic source %q: %v", layer, entry.Name(), err)})
			continue
		}
		sources = append(sources, LayeredSource{Layer: layer, Name: entry.Name(), Content: string(data)})
	}
	return sources, issues
}

// LoadEngine builds an Engine and loads every source from all layers in
// order, so higher layers override lower-layer definitions with the same
// name. The first broken source aborts the load with an error; use
// LoadWithDiagnostics to skip broken sources instead.
func LoadEngine(options SourcesOptions) (*Engine, error) {
	sources, err := LoadSources(options)
	if err != nil {
		return nil, err
	}
	engine := newEngine(options)
	for _, source := range sources {
		if err := engine.Load(source.Content); err != nil {
			return nil, fmt.Errorf("load %s logic source %q: %w", source.Layer, source.Name, err)
		}
	}
	return engine, nil
}

// LoadIssue describes one problem found while loading logic sources. A
// broken source never prevents lower-layer definitions from working: the
// file is skipped and the issue stays visible here.
type LoadIssue struct {
	Layer    Layer
	File     string
	Position string
	Message  string
}

// String formats the issue with its layer, file, and position when known.
func (i LoadIssue) String() string {
	location := i.Layer.String()
	if i.File != "" {
		location += " " + i.File
	}
	if i.Position != "" {
		location += ": " + i.Position
	}
	return location + ": " + i.Message
}

// LoadWithDiagnostics builds an Engine from all layers, skipping broken
// sources and collecting every problem: an unreadable directory contributes
// an issue and no sources, a broken source file is skipped so definitions
// from lower layers keep working. Issues are returned in load order.
func LoadWithDiagnostics(options SourcesOptions) (*Engine, []LoadIssue) {
	engine, issues, _ := loadWithReport(options)
	return engine, issues
}

// loadWithReport loads all layers like LoadWithDiagnostics and additionally
// returns the sources that were evaluated into the engine, in load order. A
// source with a load error is not part of the result: its definitions did
// not reliably make it into the engine.
func loadWithReport(options SourcesOptions) (*Engine, []LoadIssue, []LayeredSource) {
	sources, issues := loadSources(options)
	engine := newEngine(options)
	loaded := make([]LayeredSource, 0, len(sources))
	for _, source := range sources {
		if err := engine.Load(source.Content); err != nil {
			issues = append(issues, newLoadIssue(source, err))
			continue
		}
		loaded = append(loaded, source)
	}
	return engine, issues, loaded
}

// newEngine builds the engine for a load, applying the limits override when
// the caller provided one.
func newEngine(options SourcesOptions) *Engine {
	if options.Limits != nil {
		return NewWithLimits(*options.Limits)
	}
	return New()
}

func newLoadIssue(source LayeredSource, err error) LoadIssue {
	issue := LoadIssue{Layer: source.Layer, File: source.Name, Message: err.Error()}
	var logicErr *Error
	if errors.As(err, &logicErr) {
		issue.Position = logicErr.Position
		issue.Message = logicErr.Message
	}
	return issue
}
