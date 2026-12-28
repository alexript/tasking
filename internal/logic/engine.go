// Package logic hosts the embedded business-logic interpreter. The zygomys
// interpreter stays behind this package's API so that swapping the
// interpreter never leaks its types into the rest of the codebase.
package logic

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	zygo "github.com/glycerine/zygomys/v9/zygo"
)

// Engine is a single embedded logic interpreter environment. Evaluations
// are serialized: the embedded interpreter is not safe for concurrent use.
// After an execution limit breach the engine is tainted and every operation
// fails fast until the layers are reloaded into a fresh engine.
type Engine struct {
	env    *zygo.Zlisp
	limits Limits

	mu      sync.Mutex
	guard   atomic.Pointer[runGuard]
	tainted atomic.Bool

	// registered holds the names added through Register, in registration
	// order; RegisteredPrimitives renders them sorted.
	registered []string
}

// New creates an empty logic environment with DefaultLimits.
func New() *Engine {
	return NewWithLimits(DefaultLimits())
}

// NewWithLimits creates an empty logic environment with the given execution
// limits. A zero field disables that limit.
var engineInitMu sync.Mutex

func NewWithLimits(limits Limits) *Engine {
	engineInitMu.Lock()
	env := zygo.NewZlispSandbox()
	engineInitMu.Unlock()
	engine := &Engine{env: env, limits: limits}
	engine.env.AddPreHook(func(_ *zygo.Zlisp, _ string, _ []zygo.Sexp) {
		if guard := engine.guard.Load(); guard != nil {
			guard.preCall()
		}
	})
	engine.env.AddPostHook(func(_ *zygo.Zlisp, _ string, _ zygo.Sexp) {
		if guard := engine.guard.Load(); guard != nil {
			guard.postCall()
		}
	})
	return engine
}

// Load parses and runs source code, adding its definitions to the
// environment. Syntax errors carry the line number in the error message.
func (e *Engine) Load(source string) error {
	_, err := withGuard(e, func() (struct{}, error) {
		if err := e.loadString(source); err != nil {
			return struct{}{}, wrapError(e.env, err)
		}
		_, err := e.env.Run()
		return struct{}{}, wrapError(e.env, err)
	})
	return err
}

// Eval evaluates a single expression and returns its string form.
func (e *Engine) Eval(expression string) (string, error) {
	return withGuard(e, func() (string, error) {
		if err := e.loadString(expression); err != nil {
			return "", wrapError(e.env, err)
		}
		value, err := e.env.Run()
		if err != nil {
			return "", wrapError(e.env, err)
		}
		return value.SexpString(nil), nil
	})
}

// Register adds a Go primitive under the given name, callable from logic
// source. Primitive names must be valid logic symbols: use camelCase, as
// hyphens tokenize as the minus operator.
func (e *Engine) Register(name string, primitive func(args []Value) (Value, error)) {
	e.mu.Lock()
	e.registered = append(e.registered, name)
	e.mu.Unlock()
	e.env.AddFunction(name, func(_ *zygo.Zlisp, _ string, args []zygo.Sexp) (zygo.Sexp, error) {
		values := make([]Value, len(args))
		for i, arg := range args {
			values[i] = Value{sexp: arg}
		}
		result, err := primitive(values)
		if err != nil {
			return zygo.SexpNull, err
		}
		return result.sexp, nil
	})
}

// Call invokes a logic function previously defined by Load, passing typed
// values and returning the typed result.
func (e *Engine) Call(function string, args ...Value) (Value, error) {
	return withGuard(e, func() (Value, error) {
		target, found := e.env.FindObject(function)
		if !found {
			return Value{}, &Error{Message: fmt.Sprintf("logic: undefined function %q", function)}
		}
		fn, ok := target.(*zygo.SexpFunction)
		if !ok {
			return Value{}, fmt.Errorf("logic: %q is not a logic function", function)
		}
		sexps := make([]zygo.Sexp, len(args))
		for i, arg := range args {
			sexps[i] = arg.sexp
		}
		result, err := e.env.Apply(fn, sexps)
		if err != nil {
			return Value{}, wrapError(e.env, err)
		}
		return Value{sexp: result}, nil
	})
}

// Tainted reports whether the engine is exhausted after an execution-limit
// breach. A tainted engine rejects every operation until the layers are
// reloaded into a fresh engine; hosts must not mutate or evaluate a tainted
// engine, because a timed-out evaluation keeps running in the background.
func (e *Engine) Tainted() bool {
	return e.tainted.Load()
}

// RegisteredPrimitives returns the sorted names of the primitives added
// through Register. The registry comparison test matches the result against
// the host primitive registry so a manual registration cannot drift away
// from the documented reference.
func (e *Engine) RegisteredPrimitives() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	names := append([]string(nil), e.registered...)
	sort.Strings(names)
	return names
}

// HasFunction reports whether the engine defines a callable logic function
// with the given name. Host code uses it to fall back to the built-in Go
// rule when a logic source does not override it.
func (e *Engine) HasFunction(name string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	target, found := e.env.FindObject(name)
	if !found {
		return false
	}
	_, ok := target.(*zygo.SexpFunction)
	return ok
}

// Value is a logic value exchanged between Go and logic source. It is an
// opaque handle; inspect it with the typed accessors.
type Value struct {
	sexp zygo.Sexp
}

// Int builds an integer logic value.
func Int(v int64) Value {
	return Value{sexp: &zygo.SexpInt{Val: v}}
}

// Str builds a string logic value.
func Str(s string) Value {
	return Value{sexp: &zygo.SexpStr{S: s}}
}

// Strings builds a list logic value from strings.
func Strings(items ...string) Value {
	expressions := make([]zygo.Sexp, len(items))
	for i, item := range items {
		expressions[i] = &zygo.SexpStr{S: item}
	}
	return Value{sexp: zygo.MakeList(expressions)}
}

// Bool builds a boolean logic value.
func Bool(b bool) Value {
	return Value{sexp: &zygo.SexpBool{Val: b}}
}

// Int reads the value as an integer.
func (v Value) Int() (int64, bool) {
	i, ok := v.sexp.(*zygo.SexpInt)
	if !ok {
		return 0, false
	}
	return i.Val, true
}

// String reads the value as a string.
func (v Value) String() (string, bool) {
	s, ok := v.sexp.(*zygo.SexpStr)
	if !ok {
		return "", false
	}
	return s.S, true
}

// Bool reads the value as a boolean.
func (v Value) Bool() (bool, bool) {
	b, ok := v.sexp.(*zygo.SexpBool)
	if !ok {
		return false, false
	}
	return b.Val, true
}

// Strings reads the value as a list of strings.
func (v Value) Strings() ([]string, bool) {
	items, err := zygo.ListToArray(v.sexp)
	if err != nil {
		return nil, false
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		text, ok := item.(*zygo.SexpStr)
		if !ok {
			return nil, false
		}
		result = append(result, text.S)
	}
	return result, true
}

// StringForm returns the logic-source representation of the value.
func (v Value) StringForm() string {
	if v.sexp == nil {
		return "nil"
	}
	return v.sexp.SexpString(nil)
}

// Error describes a logic evaluation failure. Message carries the
// interpreter message, which already includes the line number for syntax
// errors. Position carries the source position reported for runtime errors,
// and is empty when the interpreter does not provide one.
type Error struct {
	Message  string
	Position string
}

// Error formats the failure with its position when one is known.
func (e *Error) Error() string {
	if e.Position == "" {
		return e.Message
	}
	return e.Position + ": " + e.Message
}

func wrapError(env *zygo.Zlisp, err error) error {
	if err == nil {
		return nil
	}
	return &Error{Message: err.Error(), Position: positionFromTrace(env.GetStackTrace(err))}
}

// positionFromTrace extracts the "file:line" position from the first line of
// an interpreter stack trace ("error in __main:16: ...").
func positionFromTrace(trace string) string {
	line, _, _ := strings.Cut(trace, "\n")
	rest, ok := strings.CutPrefix(line, "error in ")
	if !ok {
		return ""
	}
	if idx := strings.LastIndex(rest, ": "); idx >= 0 {
		return rest[:idx]
	}
	return ""
}
