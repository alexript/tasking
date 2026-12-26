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
// An empty directory disables the layer.
type SourcesOptions struct {
	PersonalDir string
	ProjectDir  string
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
// highest priority. Missing layer directories contribute no sources.
func LoadSources(options SourcesOptions) ([]LayeredSource, error) {
	sources := []LayeredSource{}
	for _, source := range BuiltinSources() {
		sources = append(sources, LayeredSource{Layer: LayerBuiltin, Name: source.Name, Content: source.Content})
	}
	for _, layerDir := range []struct {
		layer Layer
		path  string
	}{
		{LayerPersonal, options.PersonalDir},
		{LayerProject, options.ProjectDir},
	} {
		layerSources, err := readLayerDirectory(layerDir.layer, layerDir.path)
		if err != nil {
			return nil, err
		}
		sources = append(sources, layerSources...)
	}
	return sources, nil
}

// readLayerDirectory lists the .lisp files of one layer. os.ReadDir returns
// entries sorted by name, which keeps the load order deterministic.
func readLayerDirectory(layer Layer, directory string) ([]LayeredSource, error) {
	if directory == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s logic directory: %w", layer, err)
	}
	var sources []LayeredSource
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".lisp") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s logic source %q: %w", layer, entry.Name(), err)
		}
		sources = append(sources, LayeredSource{Layer: layer, Name: entry.Name(), Content: string(data)})
	}
	return sources, nil
}

// LoadEngine builds an Engine and loads every source from all layers in
// order, so higher layers override lower-layer definitions with the same
// name.
func LoadEngine(options SourcesOptions) (*Engine, error) {
	sources, err := LoadSources(options)
	if err != nil {
		return nil, err
	}
	engine := New()
	for _, source := range sources {
		if err := engine.Load(source.Content); err != nil {
			return nil, fmt.Errorf("load %s logic source %q: %w", source.Layer, source.Name, err)
		}
	}
	return engine, nil
}
