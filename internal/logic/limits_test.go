package logic

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestDefaultLimitsArePositive(t *testing.T) {
	limits := DefaultLimits()
	if limits.CallTimeout <= 0 {
		t.Fatalf("CallTimeout = %v, want positive", limits.CallTimeout)
	}
	if limits.MaxSteps <= 0 {
		t.Fatalf("MaxSteps = %d, want positive", limits.MaxSteps)
	}
	if limits.MaxDepth <= 0 {
		t.Fatalf("MaxDepth = %d, want positive", limits.MaxDepth)
	}
	if limits.MaxMemoryBytes <= 0 {
		t.Fatalf("MaxMemoryBytes = %d, want positive", limits.MaxMemoryBytes)
	}
}

func TestEngineWithDefaultLimitsRunsRecursion(t *testing.T) {
	engine := New()
	if err := engine.Load("(defn countdown [n] (cond (<= n 0) (quote done) (countdown (- n 1))))"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	result, err := engine.Call("countdown", Int(100))
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if got := result.StringForm(); got != "done" {
		t.Fatalf("Call result = %q, want %q", got, "done")
	}
}

func TestStepLimitTerminatesInfiniteRecursion(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxSteps = 1000
	limits.MaxDepth = 10_000
	engine := NewWithLimits(limits)
	// The addition keeps the recursion out of tail position: tail calls are
	// optimized into jumps and do not count as steps.
	if err := engine.Load("(defn spin [] (+ 1 (spin)))"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	_, err := engine.Call("spin")
	assertLimitError(t, err, LimitKindSteps)
}

func TestDepthLimitTerminatesDeepRecursion(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxDepth = 10
	engine := NewWithLimits(limits)
	// The addition keeps the recursion out of tail position, so the call
	// nesting actually grows instead of collapsing into a loop.
	if err := engine.Load("(defn dive [n] (cond (<= n 0) 0 (+ 0 (dive (- n 1)))))"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	_, err := engine.Call("dive", Int(1_000_000))
	assertLimitError(t, err, LimitKindDepth)
}

func TestMemoryLimitTerminatesAllocationLoop(t *testing.T) {
	limits := DefaultLimits()
	// Only the memory bound stays active: under -race the step budget and
	// the call timeout can both fire before heap growth is first measured.
	limits.CallTimeout = 0
	limits.MaxSteps = 0
	limits.MaxDepth = 0
	limits.MaxMemoryBytes = 1 << 20
	engine := NewWithLimits(limits)
	source := `(defn grow [] (def acc (list))
  (for [(set i 0) (< i 200000) (set i (+ i 1))]
    (set acc (cons i acc)))
  (len acc))`
	if err := engine.Load(source); err != nil {
		t.Fatalf("Load: %v", err)
	}
	_, err := engine.Call("grow")
	assertLimitError(t, err, LimitKindMemory)
}

func TestCallTimeoutTerminatesEndlessLoop(t *testing.T) {
	limits := DefaultLimits()
	limits.CallTimeout = 100 * time.Millisecond
	limits.MaxSteps = 0
	limits.MaxDepth = 0
	limits.MaxMemoryBytes = 0
	engine := NewWithLimits(limits)
	if err := engine.Load("(defn slow [] (for [(set i 0) (< i 200000) (set i (+ i 1))]) (quote done))"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	start := time.Now()
	_, err := engine.Call("slow")
	if elapsed := time.Since(start); elapsed < limits.CallTimeout {
		t.Fatalf("Call returned after %v, want at least %v", elapsed, limits.CallTimeout)
	}
	assertLimitError(t, err, LimitKindTimeout)
}

func TestLoadEnforcesStepLimit(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxSteps = 50
	engine := NewWithLimits(limits)
	err := engine.Load("(for [(set i 0) (< i 100) (set i (+ i 1))])")
	assertLimitError(t, err, LimitKindSteps)
}

func TestEngineFailsFastAfterLimitBreach(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxSteps = 100
	engine := NewWithLimits(limits)
	if err := engine.Load("(defn spin [] (+ 1 (spin))) (defn fine [] 42)"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if _, err := engine.Call("spin"); err == nil {
		t.Fatal("Call spin: expected a limit error")
	}
	_, err := engine.Call("fine")
	if err == nil {
		t.Fatal("Call fine: expected the tainted engine to fail fast")
	}
	var logicErr *Error
	if !errors.As(err, &logicErr) {
		t.Fatalf("tainted engine error is %T, want *Error", err)
	}
	if !strings.Contains(logicErr.Message, "reload") {
		t.Fatalf("tainted engine error = %q, want it to mention reloading", logicErr.Message)
	}
}

func TestEvalEnforcesLimits(t *testing.T) {
	limits := DefaultLimits()
	limits.MaxSteps = 20
	engine := NewWithLimits(limits)
	_, err := engine.Eval("(for [(set i 0) (< i 100) (set i (+ i 1))])")
	assertLimitError(t, err, LimitKindSteps)
}

func TestConcurrentCallsAreSerialized(t *testing.T) {
	engine := New()
	if err := engine.Load("(defn twice [x] (+ x x))"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() {
			for j := 0; j < 50; j++ {
				result, err := engine.Call("twice", Int(21))
				if err != nil {
					errs <- err
					return
				}
				if got, ok := result.Int(); !ok || got != 42 {
					errs <- errors.New("wrong result")
					return
				}
			}
			errs <- nil
		}()
	}
	for i := 0; i < 8; i++ {
		if err := <-errs; err != nil {
			t.Fatalf("concurrent Call: %v", err)
		}
	}
}

func TestLoadWithDiagnosticsAppliesLimits(t *testing.T) {
	project := t.TempDir()
	writeLisp(t, project, "spin.lisp", "(defn spin [] (+ 1 (spin)))\n")
	limits := DefaultLimits()
	limits.MaxSteps = 100
	engine, issues := LoadWithDiagnostics(SourcesOptions{ProjectDir: project, Limits: &limits})
	if len(issues) != 0 {
		t.Fatalf("LoadWithDiagnostics issues = %v, want none", issues)
	}
	_, err := engine.Call("spin")
	assertLimitError(t, err, LimitKindSteps)
}

func assertLimitError(t *testing.T, err error, kind LimitKind) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected a %s limit error, got nil", kind)
	}
	var limitErr *LimitError
	if !errors.As(err, &limitErr) {
		t.Fatalf("error is %T (%v), want *LimitError", err, err)
	}
	if limitErr.Kind != kind {
		t.Fatalf("LimitError.Kind = %q, want %q", limitErr.Kind, kind)
	}
	wantMessage := map[LimitKind]string{
		LimitKindSteps:   "step limit exceeded",
		LimitKindDepth:   "call depth limit exceeded",
		LimitKindMemory:  "memory limit exceeded",
		LimitKindTimeout: "call timed out after",
	}[kind]
	if !strings.Contains(limitErr.Message, wantMessage) {
		t.Fatalf("LimitError.Message = %q, want it to contain %q", limitErr.Message, wantMessage)
	}
	if limitErr.Error() != limitErr.Message {
		t.Fatalf("LimitError.Error() = %q, want Message %q", limitErr.Error(), limitErr.Message)
	}
}
