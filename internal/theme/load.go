package theme

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gdamore/tcell/v2"
	"gopkg.in/yaml.v3"
)

const themesDirectory = "tasking/themes"

type fileTheme struct {
	Name                        string `yaml:"name"`
	Label                       string `yaml:"label"`
	PrimitiveBackgroundColor    string `yaml:"primitive-background"`
	ContrastBackgroundColor     string `yaml:"contrast-background"`
	MoreContrastBackgroundColor string `yaml:"more-contrast-background"`
	BorderColor                 string `yaml:"border"`
	TitleColor                  string `yaml:"title"`
	GraphicsColor               string `yaml:"graphics"`
	PrimaryTextColor            string `yaml:"primary-text"`
	SecondaryTextColor          string `yaml:"secondary-text"`
	TertiaryTextColor           string `yaml:"tertiary-text"`
	InverseTextColor            string `yaml:"inverse-text"`
	ContrastSecondaryTextColor  string `yaml:"contrast-secondary-text"`
	Accent                      string `yaml:"accent"`
	Muted                       string `yaml:"muted"`
	Highlight                   string `yaml:"highlight"`
	Error                       string `yaml:"error"`
	ButtonBackground            string `yaml:"button-background"`
	ButtonText                  string `yaml:"button-text"`
	ButtonDisabledText          string `yaml:"button-disabled-text"`
}

func Load() (*Registry, error) {
	paths, err := customFiles()
	if err != nil {
		return nil, err
	}
	return LoadCustom(paths)
}

func LoadCustom(paths []string) (*Registry, error) {
	registry := Builtins()
	for _, path := range paths {
		custom, err := loadFile(path)
		if err != nil {
			return nil, err
		}
		if err := registry.addCustom(custom); err != nil {
			return nil, fmt.Errorf("load theme %s: %w", path, err)
		}
	}
	registry.sortCustom()
	return registry, nil
}

func loadFile(path string) (Theme, error) {
	file, err := os.Open(path)
	if err != nil {
		return Theme{}, fmt.Errorf("load theme %s: %w", path, err)
	}
	defer file.Close()
	var definition fileTheme
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	if err := decoder.Decode(&definition); err != nil {
		return Theme{}, fmt.Errorf("load theme %s: %w", path, err)
	}
	definition.Name = strings.TrimSpace(definition.Name)
	if definition.Name == "" {
		return Theme{}, fmt.Errorf("theme %s has no name", path)
	}

	custom := Default()
	custom.Name = definition.Name
	custom.Label = strings.TrimSpace(definition.Label)
	custom.Source = path
	overrides := []struct {
		value  string
		target *tcell.Color
	}{
		{definition.PrimitiveBackgroundColor, &custom.Styles.PrimitiveBackgroundColor},
		{definition.ContrastBackgroundColor, &custom.Styles.ContrastBackgroundColor},
		{definition.MoreContrastBackgroundColor, &custom.Styles.MoreContrastBackgroundColor},
		{definition.BorderColor, &custom.Styles.BorderColor},
		{definition.TitleColor, &custom.Styles.TitleColor},
		{definition.GraphicsColor, &custom.Styles.GraphicsColor},
		{definition.PrimaryTextColor, &custom.Styles.PrimaryTextColor},
		{definition.SecondaryTextColor, &custom.Styles.SecondaryTextColor},
		{definition.TertiaryTextColor, &custom.Styles.TertiaryTextColor},
		{definition.InverseTextColor, &custom.Styles.InverseTextColor},
		{definition.ContrastSecondaryTextColor, &custom.Styles.ContrastSecondaryTextColor},
		{definition.Accent, &custom.Accent},
		{definition.Muted, &custom.Muted},
		{definition.Highlight, &custom.Highlight},
		{definition.Error, &custom.Error},
		{definition.ButtonBackground, &custom.ButtonBackground},
		{definition.ButtonText, &custom.ButtonText},
		{definition.ButtonDisabledText, &custom.ButtonDisabledText},
	}
	for _, override := range overrides {
		value := strings.TrimSpace(override.value)
		if value == "" {
			continue
		}
		color := tcell.GetColor(value)
		if color == tcell.ColorDefault && !strings.EqualFold(value, "default") {
			return Theme{}, fmt.Errorf("theme %s has invalid color %q", path, value)
		}
		*override.target = color
	}
	if failures := lowContrastFailures(custom); len(failures) > 0 {
		return Theme{}, fmt.Errorf("theme %s (%s) low contrast text pairs: %s", custom.Name, path, strings.Join(failures, "; "))
	}
	return custom, nil
}

func customFiles() ([]string, error) {
	directories := systemDirectories()
	for index := len(directories)/2 - 1; index >= 0; index-- {
		opposite := len(directories) - 1 - index
		directories[index], directories[opposite] = directories[opposite], directories[index]
	}
	directories = append(directories, userDirectory())

	var paths []string
	for _, directory := range directories {
		root := filepath.Join(directory, themesDirectory)
		entries, err := os.ReadDir(root)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read theme directory %s: %w", root, err)
		}
		for _, entry := range entries {
			extension := strings.ToLower(filepath.Ext(entry.Name()))
			if extension != ".yaml" && extension != ".yml" {
				continue
			}
			path := filepath.Join(root, entry.Name())
			info, err := os.Stat(path)
			if err != nil {
				return nil, fmt.Errorf("inspect theme %s: %w", path, err)
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("theme %s is not a regular file", path)
			}
			paths = append(paths, path)
		}
	}
	return paths, nil
}

func systemDirectories() []string {
	value := os.Getenv("XDG_CONFIG_DIRS")
	if value == "" {
		return defaultSystemDirectories(runtime.GOOS)
	}
	parts := filepath.SplitList(value)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func defaultSystemDirectories(goos string) []string {
	if goos == "windows" {
		if programData := os.Getenv("ProgramData"); programData != "" {
			return []string{programData}
		}
		return []string{`C:\ProgramData`}
	}
	return []string{"/etc/xdg"}
}

func userDirectory() string {
	if value := os.Getenv("XDG_CONFIG_HOME"); value != "" {
		return value
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".config"
	}
	return filepath.Join(home, ".config")
}
