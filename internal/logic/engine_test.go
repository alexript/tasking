package logic

import "testing"

func TestEngineEval(t *testing.T) {
	engine := New()
	if err := engine.Load("(defn twice [x] (+ x x))"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	got, err := engine.Eval("(twice 21)")
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if got != "42" {
		t.Fatalf("Eval = %q, want %q", got, "42")
	}
}

func TestEngineLoadError(t *testing.T) {
	engine := New()
	if err := engine.Load("(defn broken [x]"); err == nil {
		t.Fatal("Load: expected an error for incomplete source")
	}
}

func TestEngineEvalError(t *testing.T) {
	engine := New()
	if _, err := engine.Eval("(unknownFn 1)"); err == nil {
		t.Fatal("Eval: expected an error for an undefined function")
	}
}
