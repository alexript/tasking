package tui

import (
	"testing"

	"github.com/alexript/tasking/internal/logic"
)

func TestLogicNavigationHistoryBackForwardAndBranch(t *testing.T) {
	history := newLogicNavigationHistory(3)
	if _, ok := history.back(); ok {
		t.Fatal("empty history goes back")
	}
	if _, ok := history.forward(); ok {
		t.Fatal("empty history goes forward")
	}
	first := logicNavigationLocation{page: "logic-file", layer: logic.LayerBuiltin, file: "base.lisp", line: 1}
	second := logicNavigationLocation{page: "logic-reference", detail: "entityBlocks"}
	third := logicNavigationLocation{page: "logic-diagnostics", detail: "project"}
	if !history.record(first) || !history.record(second) || !history.record(third) {
		t.Fatal("new locations were not recorded")
	}
	if history.record(third) {
		t.Fatal("current location was recorded twice")
	}
	if got, ok := history.back(); !ok || got != second {
		t.Fatalf("back = %+v, %v; want %+v", got, ok, second)
	}
	if history.record(second) {
		t.Fatal("duplicate current location truncated forward history")
	}
	if got, ok := history.forward(); !ok || got != third {
		t.Fatalf("forward after duplicate = %+v, %v; want %+v", got, ok, third)
	}

	if _, ok := history.back(); !ok {
		t.Fatal("back before branch failed")
	}
	branch := logicNavigationLocation{page: "logic-editor", layer: logic.LayerPersonal, file: "mine.lisp", line: 4}
	if !history.record(branch) {
		t.Fatal("branch was not recorded")
	}
	if _, ok := history.forward(); ok {
		t.Fatal("new branch kept stale forward location")
	}
	if got, ok := history.back(); !ok || got != second {
		t.Fatalf("back into branch = %+v, %v; want %+v", got, ok, second)
	}
	if got, ok := history.forward(); !ok || got != branch {
		t.Fatalf("forward into branch = %+v, %v; want %+v", got, ok, branch)
	}
}

func TestLogicNavigationHistoryBoundsDepth(t *testing.T) {
	history := newLogicNavigationHistory(2)
	first := logicNavigationLocation{file: "first"}
	second := logicNavigationLocation{file: "second"}
	third := logicNavigationLocation{file: "third"}
	history.record(first)
	history.record(second)
	history.record(third)
	if len(history.locations) != 2 || history.locations[0] != second || history.locations[1] != third {
		t.Fatalf("bounded locations = %+v, want second and third", history.locations)
	}
	if got, ok := history.back(); !ok || got != second {
		t.Fatalf("back = %+v, %v; want second", got, ok)
	}
	if _, ok := history.back(); ok {
		t.Fatal("history crossed its oldest retained location")
	}
	if got, ok := history.forward(); !ok || got != third {
		t.Fatalf("forward = %+v, %v; want third", got, ok)
	}
}

func TestLogicNavigationHistoryUsesDefaultLimit(t *testing.T) {
	history := newLogicNavigationHistory(0)
	if history.limit != defaultLogicNavigationLimit || history.current != -1 {
		t.Fatalf("default history = %+v", history)
	}
}
