package logic

import (
	"fmt"
	"runtime"
	"time"
)

// Limits bounds the resources one logic evaluation may consume. A zero
// value in a field disables that limit. Engines created with New use
// DefaultLimits; override them with NewWithLimits or SetLimits.
type Limits struct {
	// CallTimeout bounds one Load, Eval, or Call. When it fires, the
	// evaluation returns a *LimitError of kind LimitKindTimeout and the
	// engine is tainted: the interpreter cannot be interrupted, so the
	// evaluation keeps running in the background while every subsequent
	// operation on the engine fails fast until the layers are reloaded.
	CallTimeout time.Duration
	// MaxSteps bounds the number of function invocations (lisp and host
	// primitives alike) during one evaluation.
	MaxSteps int64
	// MaxDepth bounds the nesting of function invocations during one
	// evaluation, guarding against unbounded recursion.
	MaxDepth int
	// MaxMemoryBytes bounds the heap growth (in bytes) during one
	// evaluation, measured against the allocation at its start.
	MaxMemoryBytes int64
}

// DefaultLimits returns the limits applied to engines created with New.
func DefaultLimits() Limits {
	return Limits{
		CallTimeout:    2 * time.Second,
		MaxSteps:       1_000_000,
		MaxDepth:       500,
		MaxMemoryBytes: 64 << 20,
	}
}

// LimitKind identifies which execution limit terminated an evaluation.
type LimitKind string

const (
	LimitKindSteps   LimitKind = "steps"
	LimitKindDepth   LimitKind = "depth"
	LimitKindMemory  LimitKind = "memory"
	LimitKindTimeout LimitKind = "timeout"
)

// LimitError reports an evaluation terminated because a Limits bound was
// exceeded. The engine is tainted after any limit breach: reload the logic
// layers before evaluating again.
type LimitError struct {
	Kind    LimitKind
	Message string
}

// Error returns the human-readable failure description.
func (e *LimitError) Error() string { return e.Message }

// heapCheckInterval is the step interval between heap measurements. Reading
// memory statistics is comparatively expensive, so the check is amortized.
const heapCheckInterval = 4096

// runGuard carries the per-evaluation accounting installed through the
// interpreter call hooks. The engine keeps it in an atomic pointer: hooks
// run on the evaluation goroutine, while the engine swaps guards between
// evaluations.
type runGuard struct {
	limits   Limits
	steps    int64
	depth    int
	baseHeap uint64
}

func newRunGuard(limits Limits) *runGuard {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return &runGuard{limits: limits, baseHeap: stats.HeapAlloc}
}

// preCall accounts for one function invocation and panics with a
// *LimitError when a bound is exceeded. The panic unwinds the evaluation;
// withGuard recovers it and taints the engine.
func (g *runGuard) preCall() {
	g.steps++
	g.depth++
	if limit := g.limits.MaxSteps; limit > 0 && g.steps > limit {
		panic(&LimitError{Kind: LimitKindSteps, Message: fmt.Sprintf("logic: step limit exceeded (%d steps)", limit)})
	}
	if limit := g.limits.MaxDepth; limit > 0 && g.depth > limit {
		panic(&LimitError{Kind: LimitKindDepth, Message: fmt.Sprintf("logic: call depth limit exceeded (%d)", limit)})
	}
	if limit := g.limits.MaxMemoryBytes; limit > 0 && g.steps%heapCheckInterval == 0 {
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		if growth := stats.HeapAlloc - g.baseHeap; int64(growth) > limit {
			panic(&LimitError{Kind: LimitKindMemory, Message: fmt.Sprintf("logic: memory limit exceeded (%d bytes)", limit)})
		}
	}
}

// postCall rebalances the nesting counter. Interpreter error paths may skip
// the matching post-hook, so the counter is clamped at zero.
func (g *runGuard) postCall() {
	if g.depth > 0 {
		g.depth--
	}
}

// errEngineExhausted is returned by every engine operation after a limit
// breach until the layers are reloaded into a fresh engine.
var errEngineExhausted = &Error{Message: "logic: engine is exhausted after an execution limit breach; reload the logic layers"}

// outcome carries one evaluation result through the timeout select.
type outcome[T any] struct {
	value T
	err   error
}

// withGuard serializes evaluations on the engine (the embedded interpreter
// is not safe for concurrent use), installs the accounting hooks, and
// enforces the call timeout. Any limit breach taints the engine.
func withGuard[T any](e *Engine, fn func() (T, error)) (T, error) {
	var zero T
	e.mu.Lock()
	if e.tainted.Load() {
		e.mu.Unlock()
		return zero, errEngineExhausted
	}
	guard := newRunGuard(e.limits)
	e.guard.Store(guard)
	result := make(chan outcome[T], 1)
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				e.tainted.Store(true)
				result <- outcome[T]{err: panicError(recovered)}
			}
		}()
		value, err := fn()
		result <- outcome[T]{value: value, err: err}
	}()
	finish := func(out outcome[T]) (T, error) {
		e.guard.Store(nil)
		e.mu.Unlock()
		return out.value, out.err
	}
	if e.limits.CallTimeout > 0 {
		timer := time.NewTimer(e.limits.CallTimeout)
		defer timer.Stop()
		select {
		case out := <-result:
			return finish(out)
		case <-timer.C:
			e.tainted.Store(true)
			return finish(outcome[T]{err: &LimitError{
				Kind:    LimitKindTimeout,
				Message: fmt.Sprintf("logic: call timed out after %s", e.limits.CallTimeout),
			}})
		}
	}
	return finish(<-result)
}

// panicError converts a recovered interpreter panic into an error value.
func panicError(recovered any) error {
	if limitErr, ok := recovered.(*LimitError); ok {
		return limitErr
	}
	return &Error{Message: fmt.Sprintf("logic: interpreter panic: %v", recovered)}
}
