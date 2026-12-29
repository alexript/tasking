package theme

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	catppuccin "github.com/catppuccin/go"
	"github.com/gdamore/tcell/v2"
)

func useThemeDirectories(t *testing.T, home string, directories ...string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CONFIG_DIRS", strings.Join(directories, string(os.PathListSeparator)))
}

func writeTheme(t *testing.T, directory, name, contents string) {
	t.Helper()
	path := filepath.Join(directory, themesDirectory, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestBuiltins(t *testing.T) {
	registry := Builtins()
	if len(registry.List()) != 7 {
		t.Fatalf("built-in theme count = %d", len(registry.List()))
	}
	for _, name := range []string{"default", "dark", "light", "catppuccin-latte", "catppuccin-frappe", "catppuccin-macchiato", "catppuccin-mocha"} {
		if _, ok := registry.Get(name); !ok {
			t.Errorf("built-in theme %q was not found", name)
		}
	}
	mocha, _ := registry.Get("catppuccin-mocha")
	if got, want := mocha.Styles.PrimitiveBackgroundColor, catppuccinColor(catppuccin.Mocha.Base()); got != want {
		t.Fatalf("Mocha background = %v, want %v", got, want)
	}
	if got, want := Default().Styles, defaultStyles; got != want {
		t.Fatalf("default styles = %#v, want %#v", got, want)
	}
	for _, builtIn := range registry.List() {
		for _, kind := range []string{"epic", "story", "task", "subtask", "bug"} {
			if builtIn.KindColor(kind) == tcell.ColorDefault {
				t.Errorf("theme %s kind %s has no semantic color", builtIn.Name, kind)
			}
		}
		for _, state := range []string{"open", "ready", "blocked", "done", "deleted"} {
			if builtIn.StateColor(state) == tcell.ColorDefault {
				t.Errorf("theme %s state %s has no semantic color", builtIn.Name, state)
			}
		}
	}
	light, _ := registry.Get("light")
	if light.Highlight != tcell.ColorTeal {
		t.Fatalf("light highlight = %v", light.Highlight)
	}
	for _, name := range []string{"light", "catppuccin-latte"} {
		palette, _ := registry.Get(name)
		background := palette.Styles.PrimitiveBackgroundColor
		for role, color := range map[string]tcell.Color{
			"primary": palette.Styles.PrimaryTextColor, "secondary": palette.Styles.SecondaryTextColor,
			"graphics": palette.Styles.GraphicsColor, "accent": palette.Accent,
			"muted": palette.Muted, "highlight": palette.Highlight,
		} {
			if ratio := contrastRatio(color, background); ratio < 4.0 {
				t.Errorf("theme %s role %s contrast = %.2f", name, role, ratio)
			}
		}
	}
	if got := ColorTag(tcell.ColorDefault); got != "-" {
		t.Fatalf("ColorTag(default) = %q", got)
	}
	if got := ColorTag(tcell.GetColor("#12abef")); got != "#12abef" {
		t.Fatalf("ColorTag(RGB) = %q", got)
	}
}

func TestBuiltinControlContrast(t *testing.T) {
	for _, palette := range Builtins().List() {
		t.Run(palette.Name, func(t *testing.T) {
			styles := palette.Styles
			pairs := []struct {
				name       string
				foreground tcell.Color
				background tcell.Color
			}{
				{"label", palette.Muted, styles.PrimitiveBackgroundColor},
				{"field/separator", palette.Muted, styles.PrimitiveBackgroundColor},
				{"field/display", styles.PrimaryTextColor, styles.ContrastBackgroundColor},
				{"field/focus", styles.PrimaryTextColor, styles.MoreContrastBackgroundColor},
				{"field/editing", styles.PrimaryTextColor, styles.MoreContrastBackgroundColor},
				{"focus/marker", palette.Highlight, styles.ContrastBackgroundColor},
				{"selector", styles.SecondaryTextColor, styles.ContrastBackgroundColor},
				{"selector/options", styles.ContrastSecondaryTextColor, styles.ContrastBackgroundColor},
				{"checkbox", styles.PrimaryTextColor, styles.ContrastBackgroundColor},
				{"button/unselected", palette.ButtonText, palette.ButtonBackground},
				{"button/disabled", palette.ButtonDisabledText, palette.ButtonBackground},
				{"button/activated", styles.PrimitiveBackgroundColor, palette.Highlight},
				{"tree/selected", styles.PrimaryTextColor, styles.MoreContrastBackgroundColor},
				{"status", palette.Highlight, styles.PrimitiveBackgroundColor},
				{"error", palette.Error, styles.PrimitiveBackgroundColor},
			}
			for _, pair := range pairs {
				if ratio := contrastRatio(pair.foreground, pair.background); ratio < 4.5 {
					t.Errorf("%s contrast = %.2f:1, want >= 4.5:1", pair.name, ratio)
				}
			}
			if palette.ButtonBackground == styles.ContrastBackgroundColor {
				t.Errorf("unselected button background equals the editable field background")
			}
			if palette.ButtonText == palette.ButtonDisabledText {
				t.Errorf("disabled button text is indistinguishable from the unselected button text")
			}
		})
	}
}

func TestLoadCustomThemesAndXDGPriority(t *testing.T) {
	low := t.TempDir()
	high := t.TempDir()
	user := t.TempDir()
	useThemeDirectories(t, user, high, low)
	writeTheme(t, low, "shared.yaml", "name: shared\nlabel: Low\naccent: '#010203'\n")
	writeTheme(t, low, "alpha.yml", "name: alpha\nlabel: Alpha\n")
	writeTheme(t, high, "shared.yaml", "name: shared\nlabel: High\nprimary-text: '#112233'\n")
	writeTheme(t, user, "shared.yaml", "name: shared\nlabel: User shared\nmuted: '#445566'\n")
	writeTheme(t, user, "zeta.yaml", "name: zeta\nlabel: Zeta\n")
	if err := os.WriteFile(filepath.Join(user, themesDirectory, "ignored.txt"), []byte("name: ignored"), 0o600); err != nil {
		t.Fatal(err)
	}

	registry, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.List()) != 10 {
		t.Fatalf("theme count = %d, want 10", len(registry.List()))
	}
	shared, ok := registry.Get("shared")
	if !ok || shared.Label != "User shared" || shared.Muted != tcell.GetColor("#445566") {
		t.Fatalf("shared theme = %#v", shared)
	}
	if shared.Styles.PrimaryTextColor != Default().Styles.PrimaryTextColor {
		t.Fatal("partial custom theme did not inherit default colors")
	}
	themes := registry.List()
	if themes[7].Name != "alpha" || themes[8].Name != "shared" || themes[9].Name != "zeta" {
		t.Fatalf("custom theme order = %#v", themes[7:])
	}
}

func TestSystemThemePriorityFollowsXDGDirectoryOrder(t *testing.T) {
	low := t.TempDir()
	high := t.TempDir()
	user := t.TempDir()
	writeTheme(t, low, "shared.yaml", "name: shared\nlabel: Low\naccent: '#010203'\n")
	writeTheme(t, high, "shared.yaml", "name: shared\nlabel: High\naccent: '#112233'\n")

	useThemeDirectories(t, user, high, low)
	registry, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	shared, _ := registry.Get("shared")
	if shared.Label != "High" || shared.Accent != tcell.GetColor("#112233") {
		t.Fatalf("high-priority theme = %#v", shared)
	}

	useThemeDirectories(t, user, low, high)
	registry, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	shared, _ = registry.Get("shared")
	if shared.Label != "Low" || shared.Accent != tcell.GetColor("#010203") {
		t.Fatalf("reordered theme = %#v", shared)
	}
}

func TestDefaultSystemDirectories(t *testing.T) {
	t.Setenv("ProgramData", `D:\ProgramData`)
	if got, want := defaultSystemDirectories("windows"), []string{`D:\ProgramData`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Windows directories = %#v, want %#v", got, want)
	}
	t.Setenv("ProgramData", "")
	if got, want := defaultSystemDirectories("windows"), []string{`C:\ProgramData`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Windows default = %#v, want %#v", got, want)
	}
	if got, want := defaultSystemDirectories("linux"), []string{"/etc/xdg"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Unix default = %#v, want %#v", got, want)
	}
}

func TestLoadCustomThemeErrors(t *testing.T) {
	tests := []struct {
		name     string
		contents string
		message  string
	}{
		{name: "missing name", contents: "label: Missing\n", message: "has no name"},
		{name: "invalid color", contents: "name: bad\naccent: not-a-color\n", message: "invalid color"},
		{name: "malformed YAML", contents: "name: [\n", message: "load theme"},
		{name: "unknown field", contents: "name: bad\nunknown: value\n", message: "field unknown not found"},
		{name: "built-in conflict", contents: "name: default\n", message: "conflicts with a built-in"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			useThemeDirectories(t, directory)
			writeTheme(t, directory, "theme.yaml", test.contents)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("Load() error = %v, want containing %q", err, test.message)
			}
		})
	}

	t.Run("non-regular file", func(t *testing.T) {
		directory := t.TempDir()
		useThemeDirectories(t, directory)
		if err := os.MkdirAll(filepath.Join(directory, themesDirectory, "bad.yaml"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "not a regular file") {
			t.Fatalf("Load() error = %v", err)
		}
	})
}

func contrastRatio(foreground, background tcell.Color) float64 {
	foregroundValue := foreground.Hex()
	backgroundValue := background.Hex()
	channel := func(value int32, shift uint) float64 {
		component := float64((value>>shift)&0xff) / 255
		if component <= 0.04045 {
			return component / 12.92
		}
		return math.Pow((component+0.055)/1.055, 2.4)
	}
	luminance := func(value int32) float64 {
		return 0.2126*channel(value, 16) + 0.7152*channel(value, 8) + 0.0722*channel(value, 0)
	}
	left, right := luminance(foregroundValue), luminance(backgroundValue)
	if left < right {
		left, right = right, left
	}
	return (left + 0.05) / (right + 0.05)
}
