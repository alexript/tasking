package theme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLowContrastFailuresBuiltinsClean(t *testing.T) {
	for _, builtin := range Builtins().List() {
		if failures := lowContrastFailures(builtin); len(failures) != 0 {
			t.Fatalf("built-in %s has low contrast failures: %v", builtin.Name, failures)
		}
	}
	if len(lowContrastFailures(Default())) != 0 {
		t.Fatalf("Default() has low contrast failures: %v", lowContrastFailures(Default()))
	}
}

func TestLoadCustomContrastValidation(t *testing.T) {
	const validOcean = `name: ocean
label: Ocean
primitive-background: '#102030'
contrast-background: '#182838'
border: '#587890'
primary-text: '#e0f0ff'
accent: '#40c0d0'
highlight: '#f0c060'
muted: '#909090'
tertiary-text: '#909090'
more-contrast-background: '#283848'
error: '#ff6b6b'
`
	t.Run("valid full theme via loadFile and LoadCustom", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "ocean.yaml")
		if err := writeFileString(path, validOcean); err != nil {
			t.Fatal(err)
		}
		loaded, err := loadFile(path)
		if err != nil {
			t.Fatalf("loadFile valid theme failed: %v", err)
		}
		if loaded.Name != "ocean" {
			t.Fatalf("loaded theme name = %q", loaded.Name)
		}
		registry, err := LoadCustom([]string{path})
		if err != nil {
			t.Fatalf("LoadCustom valid theme failed: %v", err)
		}
		if _, ok := registry.Get("ocean"); !ok {
			t.Fatal("custom ocean theme missing from registry")
		}
	})

	t.Run("valid partial theme inherits default contrast", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "partial.yaml")
		if err := writeFileString(path, "name: partial\naccent: '#80c0ff'\n"); err != nil {
			t.Fatal(err)
		}
		if _, err := loadFile(path); err != nil {
			t.Fatalf("valid partial theme rejected: %v", err)
		}
	})

	t.Run("multiple failures aggregated with name pair hex and ratio", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "muddy.yaml")
		def := "name: muddy\nlabel: Muddy\nprimitive-background: '#1e1e1e'\nprimary-text: '#202020'\naccent: '#222222'\n"
		if err := writeFileString(path, def); err != nil {
			t.Fatal(err)
		}
		_, err := loadFile(path)
		if err == nil {
			t.Fatal("low contrast theme accepted")
		}
		msg := err.Error()
		for _, want := range []string{"muddy", path, "low contrast", "text/plain", "accent/data", "fg=#202020", "bg=#1e1e1e", "ratio="} {
			if !strings.Contains(msg, want) {
				t.Errorf("error message missing %q:\n%s", want, msg)
			}
		}
		if strings.Count(msg, "ratio=") < 2 {
			t.Errorf("expected multiple aggregated failing pairs, got: %s", msg)
		}
		_, loadErr := LoadCustom([]string{path})
		if loadErr == nil || loadErr.Error() != err.Error() {
			t.Fatalf("LoadCustom error = %v, want same as loadFile %v", loadErr, err)
		}
	})

	t.Run("inherited default pair failing on custom background diagnosed", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "white-bg.yaml")
		if err := writeFileString(path, "name: whitebg\ncontrast-background: '#ffffff'\n"); err != nil {
			t.Fatal(err)
		}
		_, err := loadFile(path)
		if err == nil || !strings.Contains(err.Error(), "field/display") || !strings.Contains(err.Error(), "ratio=1.00") || !strings.Contains(err.Error(), "whitebg") {
			t.Fatalf("inherited contrast failure not reported clearly: %v", err)
		}
	})

	t.Run("deduplicates identical unordered hex pairs", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "same.yaml")
		def := "name: same\nprimitive-background: '#303030'\ncontrast-background: '#303030'\nmore-contrast-background: '#303030'\nprimary-text: '#303030'\n"
		if err := writeFileString(path, def); err != nil {
			t.Fatal(err)
		}
		_, err := loadFile(path)
		if err == nil {
			t.Fatal("same fg/bg theme accepted")
		}
		count := strings.Count(err.Error(), "fg=#303030 on bg=#303030 ratio=1.00")
		if count != 1 {
			t.Fatalf("identical unordered hex pair repeated %d times, want 1:\n%s", count, err.Error())
		}
	})

	t.Run("Load via XDG directories rejects low contrast custom theme", func(t *testing.T) {
		directory := t.TempDir()
		useThemeDirectories(t, directory)
		writeTheme(t, directory, "bad.yaml", "name: badcontrast\nlabel: Bad Contrast\nprimary-text: '#101010'\n")
		_, err := Load()
		if err == nil || !strings.Contains(err.Error(), "badcontrast") || !strings.Contains(err.Error(), "low contrast") {
			t.Fatalf("Load() error = %v, want low contrast diagnostic for badcontrast", err)
		}
	})
}

func writeFileString(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}
