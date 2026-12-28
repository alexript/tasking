package logic

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestSandboxDoesNotExposeExternalOrNondeterministicPrimitives(t *testing.T) {
	for _, name := range []string{
		"system", "source", "slurpf", "writef", "save", "owritef",
		"bload", "bsave", "greenpack", "getenv", "setenv", "exit",
		"togo", "fromgo", "registerDemoFunctions", "now", "random",
	} {
		t.Run(name, func(t *testing.T) {
			engine := New()
			got, err := engine.Eval(fmt.Sprintf("(defined? %q)", name))
			if err != nil {
				t.Fatalf("Eval defined? %s: %v", name, err)
			}
			if got != "false" {
				t.Fatalf("primitive %s is exposed: defined? = %s, want false", name, got)
			}
		})
	}
}

func TestSandboxRejectsFilesystemIncludeInLoadAndEval(t *testing.T) {
	path := filepath.Join(t.TempDir(), "outside.lisp")
	writeLisp(t, filepath.Dir(path), filepath.Base(path), "(def outsideValue 42)\n")
	for _, test := range []struct {
		name string
		run  func(*Engine) error
	}{
		{name: "load", run: func(engine *Engine) error {
			return engine.Load(fmt.Sprintf("(include %q)", path))
		}},
		{name: "nested definition", run: func(engine *Engine) error {
			return engine.Load(fmt.Sprintf("(defn loadOutside [] (include %q))", path))
		}},
		{name: "eval", run: func(engine *Engine) error {
			_, err := engine.Eval(fmt.Sprintf("(include %q)", path))
			return err
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := New()
			err := test.run(engine)
			if err == nil {
				t.Fatal("include succeeded, want filesystem access rejection")
			}
			if !strings.Contains(err.Error(), "include is disabled") {
				t.Fatalf("include error = %q, want disabled-form explanation", err)
			}
			if engine.HasFunction("loadOutside") {
				t.Fatal("rejected definition was installed")
			}
			got, evalErr := engine.Eval(`(defined? "outsideValue")`)
			if evalErr != nil {
				t.Fatalf("engine remains usable after rejected include: %v", evalErr)
			}
			if got != "false" {
				t.Fatal("included definition was installed")
			}
		})
	}
}

func TestLoadedLayersUseSandbox(t *testing.T) {
	project := t.TempDir()
	writeLisp(t, project, "policy.lisp", "(defn projectValue [] 42)\n")
	engine, issues := LoadWithDiagnostics(SourcesOptions{ProjectDir: project})
	if len(issues) != 0 {
		t.Fatalf("LoadWithDiagnostics issues = %v, want none", issues)
	}
	got, err := engine.Eval(`(defined? "system")`)
	if err != nil {
		t.Fatalf("Eval defined?: %v", err)
	}
	if got != "false" {
		t.Fatalf("system primitive defined? = %s, want false", got)
	}
	result, err := engine.Call("projectValue")
	if err != nil {
		t.Fatalf("Call projectValue: %v", err)
	}
	if value, ok := result.Int(); !ok || value != 42 {
		t.Fatalf("projectValue = %s, want 42", result.StringForm())
	}
}
