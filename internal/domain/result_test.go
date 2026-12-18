package domain

import (
	"errors"
	"testing"
)

func TestValidateCompletionResult(t *testing.T) {
	tests := []struct {
		name    string
		kind    Kind
		result  string
		wantErr bool
	}{
		{name: "task optional", kind: KindTask},
		{name: "subtask missing", kind: KindSubtask, wantErr: true},
		{name: "subtask whitespace", kind: KindSubtask, result: " \n\t", wantErr: true},
		{name: "subtask present", kind: KindSubtask, result: "Implemented"},
		{name: "bug missing", kind: KindBug, wantErr: true},
		{name: "bug present", kind: KindBug, result: "Fixed"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			entity := &Entity{ID: "SUB-01ARZ3NDEKTSV4RRFFQ69G5FAV", Kind: test.kind, Result: test.result}
			err := ValidateCompletionResult(entity)
			if (err != nil) != test.wantErr || test.wantErr && !errors.Is(err, ErrResultRequired) {
				t.Fatalf("ValidateCompletionResult() = %v", err)
			}
			if test.wantErr {
				var entityError *EntityError
				if !errors.As(err, &entityError) || entityError.ID != entity.ID {
					t.Fatalf("error ID = %#v", err)
				}
			}
		})
	}
	if err := ValidateCompletionResult(nil); err != nil {
		t.Fatal(err)
	}
}
