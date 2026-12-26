// Package logic hosts the embedded business-logic interpreter. The zygomys
// interpreter stays behind this package's API so that swapping the
// interpreter never leaks its types into the rest of the codebase.
package logic

import (
	zygo "github.com/glycerine/zygomys/v9/zygo"
)

// Engine is a single embedded logic interpreter environment.
type Engine struct {
	env *zygo.Zlisp
}

// New creates an empty logic environment.
func New() *Engine {
	return &Engine{env: zygo.NewZlisp()}
}

// Load parses and runs source code, adding its definitions to the
// environment.
func (e *Engine) Load(source string) error {
	if err := e.env.LoadString(source); err != nil {
		return err
	}
	_, err := e.env.Run()
	return err
}

// Eval evaluates a single expression and returns its string form.
func (e *Engine) Eval(expression string) (string, error) {
	value, err := e.env.EvalString(expression)
	if err != nil {
		return "", err
	}
	return value.SexpString(nil), nil
}
