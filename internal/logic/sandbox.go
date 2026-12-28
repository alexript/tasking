package logic

import (
	"fmt"
	"strings"

	zygo "github.com/glycerine/zygomys/v9/zygo"
)

func (e *Engine) loadString(source string) error {
	parser := e.env.NewParser()
	defer parser.Stop()
	parser.ResetAddNewInput(strings.NewReader(source))
	expressions, err := parser.ParseTokens()
	if err != nil {
		return fmt.Errorf("Error on line %d: %v (LoadStream err='%#v')", parser.Linenum(), err, err)
	}
	for _, expression := range expressions {
		if err := rejectFilesystemForms(expression); err != nil {
			return err
		}
	}
	return e.env.LoadExpressions(expressions)
}

func rejectFilesystemForms(expression zygo.Sexp) error {
	switch value := expression.(type) {
	case *zygo.SexpPair:
		if symbol, ok := value.Head.(*zygo.SexpSymbol); ok && symbol.Name() == "include" {
			return fmt.Errorf("logic: include is disabled: filesystem access is not available")
		}
		if err := rejectFilesystemForms(value.Head); err != nil {
			return err
		}
		return rejectFilesystemForms(value.Tail)
	case *zygo.SexpArray:
		for _, item := range value.Val {
			if err := rejectFilesystemForms(item); err != nil {
				return err
			}
		}
	}
	return nil
}
