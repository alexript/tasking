package logic

import (
	"errors"
	"sync"
	"testing"
)

func TestEngineInitializationIsConcurrentSafe(t *testing.T) {
	const count = 16
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(count)
	for range count {
		go func() {
			defer wg.Done()
			<-start
			engine := New()
			if err := engine.Load("(defn value [] 1)"); err != nil {
				t.Errorf("concurrent engine load: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()
}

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
	err := engine.Load("(defn broken [x]")
	if err == nil {
		t.Fatal("Load: expected an error for incomplete source")
	}
	var logicErr *Error
	if !errors.As(err, &logicErr) {
		t.Fatalf("Load error is %T, want *Error", err)
	}
}

func TestEngineEvalError(t *testing.T) {
	engine := New()
	if _, err := engine.Eval("(unknownFn 1)"); err == nil {
		t.Fatal("Eval: expected an error for an undefined function")
	}
}

func TestRegisterPrimitive(t *testing.T) {
	engine := New()
	engine.Register("hostAdd", func(args []Value) (Value, error) {
		if len(args) != 2 {
			return Value{}, errors.New("hostAdd: expected 2 args")
		}
		a, ok := args[0].Int()
		if !ok {
			return Value{}, errors.New("hostAdd: first arg must be an int")
		}
		b, ok := args[1].Int()
		if !ok {
			return Value{}, errors.New("hostAdd: second arg must be an int")
		}
		return Int(a + b), nil
	})
	if err := engine.Load("(defn doubleAdd [x] (hostAdd x x))"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	got, err := engine.Eval("(doubleAdd 21)")
	if err != nil {
		t.Fatalf("Eval: %v", err)
	}
	if got != "42" {
		t.Fatalf("Eval = %q, want %q", got, "42")
	}
}

func TestCallWithArgs(t *testing.T) {
	engine := New()
	if err := engine.Load("(defn greet [name times] (cond (<= times 0) (quote done) (greet name (- times 1))))"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	result, err := engine.Call("greet", Str("tasking"), Int(3))
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if got := result.StringForm(); got != "done" {
		t.Fatalf("Call result = %q, want %q", got, "done")
	}
}

func TestCallReturnsTypedValue(t *testing.T) {
	engine := New()
	if err := engine.Load("(defn add [a b] (+ a b))"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	result, err := engine.Call("add", Int(19), Int(23))
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	got, ok := result.Int()
	if !ok || got != 42 {
		t.Fatalf("Call result = %v (%v), want 42", result.StringForm(), ok)
	}
}

func TestCallUndefinedFunction(t *testing.T) {
	engine := New()
	if _, err := engine.Call("missingFn", Int(1)); err == nil {
		t.Fatal("Call: expected an error for an undefined function")
	}
}

func TestCallNonFunction(t *testing.T) {
	engine := New()
	if err := engine.Load("(def answer 42)"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := engine.Call("answer"); err == nil {
		t.Fatal("Call: expected an error when the symbol is not a function")
	}
}

func TestRuntimeErrorCarriesPosition(t *testing.T) {
	engine := New()
	engine.Register("hostFail", func(args []Value) (Value, error) {
		return Value{}, errors.New("host primitive failed")
	})
	if err := engine.Load(`(defn boom [x]
  (hostFail x))`); err != nil {
		t.Fatalf("Load: %v", err)
	}
	_, err := engine.Call("boom", Int(1))
	if err == nil {
		t.Fatal("Call: expected an error from the failing primitive")
	}
	var logicErr *Error
	if !errors.As(err, &logicErr) {
		t.Fatalf("Call error is %T, want *Error", err)
	}
	if logicErr.Position == "" {
		t.Fatalf("Call error %q carries no position", logicErr.Message)
	}
	if logicErr.Message == "" {
		t.Fatal("Call error carries no message")
	}
}

func TestValueAccessors(t *testing.T) {
	if got, ok := Int(7).Int(); !ok || got != 7 {
		t.Fatalf("Int() = %d, %v", got, ok)
	}
	if got, ok := Str("hi").String(); !ok || got != "hi" {
		t.Fatalf("String() = %q, %v", got, ok)
	}
	if got, ok := Bool(true).Bool(); !ok || !got {
		t.Fatalf("Bool() = %v, %v", got, ok)
	}
	if _, ok := Int(7).String(); ok {
		t.Fatal("Int value reported itself as a string")
	}
	if got := Int(7).StringForm(); got != "7" {
		t.Fatalf("StringForm() = %q, want %q", got, "7")
	}
}
