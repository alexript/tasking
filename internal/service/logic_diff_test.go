package service

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
)

func TestDiffLogicSourceReportsChangedAndMissingLines(t *testing.T) {
	service, xdg := newLogicTestService(t)
	personal := filepath.Join(xdg, "tasking", "logic")
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, personal, "rules.lisp", "same\nold\n")
	writeLogicLayerFile(t, project, "rules.lisp", "same\nnew\nlast\n")

	report, err := service.DiffLogicSource(logic.LayerPersonal, logic.LayerProject, "rules.lisp")
	if err != nil {
		t.Fatal(err)
	}
	if report.Equal || !report.Left.Exists || !report.Right.Exists {
		t.Fatalf("diff sides = %+v / %+v, equal = %v", report.Left, report.Right, report.Equal)
	}
	want := []LogicDiffLine{
		{Kind: LogicDiffContext, Text: "same", OldLine: 1, NewLine: 1},
		{Kind: LogicDiffRemoved, Text: "old", OldLine: 2},
		{Kind: LogicDiffAdded, Text: "new", NewLine: 2},
		{Kind: LogicDiffAdded, Text: "last", NewLine: 3},
	}
	if len(report.Lines) != len(want) {
		t.Fatalf("diff lines = %+v, want %+v", report.Lines, want)
	}
	for index := range want {
		if report.Lines[index] != want[index] {
			t.Fatalf("line %d = %+v, want %+v", index, report.Lines[index], want[index])
		}
	}
	again, err := service.DiffLogicSource(logic.LayerPersonal, logic.LayerProject, "rules.lisp")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(report, again) {
		t.Fatalf("repeated diff differs:\nfirst: %+v\nsecond: %+v", report, again)
	}

	writeLogicLayerFile(t, project, "rules.lisp", "same\nold\n")
	equal, err := service.DiffLogicSource(logic.LayerPersonal, logic.LayerProject, "rules.lisp")
	if err != nil || !equal.Equal {
		t.Fatalf("identical diff: equal = %v, err = %v", equal.Equal, err)
	}
	for _, line := range equal.Lines {
		if line.Kind != LogicDiffContext {
			t.Fatalf("identical diff contains a change: %+v", line)
		}
	}

	missing, err := service.DiffLogicSource(logic.LayerPersonal, logic.LayerProject, "absent.lisp")
	if err != nil {
		t.Fatal(err)
	}
	if missing.Left.Exists || missing.Right.Exists || len(missing.Lines) != 0 || !missing.Equal {
		t.Fatalf("missing diff = %+v, want two absent equal sides", missing)
	}
}

func TestDiffLogicDefinitionUsesLastOriginAndExtractsOneForm(t *testing.T) {
	service, xdg := newLogicTestService(t)
	personal := filepath.Join(xdg, "tasking", "logic")
	project := filepath.Join(service.Root(), storage.ProjectDirName, storage.LogicDirName)
	writeLogicLayerFile(t, personal, "a.lisp", "(defn shared [x]\n  (+ x 1))\n(defn unrelated [] 0)\n")
	writeLogicLayerFile(t, personal, "z.lisp", "(defn shared [x]\n  (+ x 2))\n")
	writeLogicLayerFile(t, project, "rules.lisp", "(defn shared [x]\n  (+ x 3))\n")

	report, err := service.DiffLogicDefinition(logic.LayerPersonal, logic.LayerProject, "shared")
	if err != nil {
		t.Fatal(err)
	}
	if report.Left.File != "z.lisp" || report.Right.File != "rules.lisp" || !report.Left.Exists || !report.Right.Exists {
		t.Fatalf("definition origins = %+v / %+v", report.Left, report.Right)
	}
	if report.Left.Content != "(defn shared [x]\n  (+ x 2))\n" || report.Right.Content != "(defn shared [x]\n  (+ x 3))\n" {
		t.Fatalf("definition content = %q / %q", report.Left.Content, report.Right.Content)
	}
	if strings.Contains(report.Left.Content, "unrelated") || report.Equal {
		t.Fatalf("definition diff = %+v", report)
	}

	missing, err := service.DiffLogicDefinition(logic.LayerPersonal, logic.LayerProject, "unknown")
	if err != nil {
		t.Fatal(err)
	}
	if missing.Left.Exists || missing.Right.Exists || len(missing.Lines) != 0 {
		t.Fatalf("missing definition diff = %+v", missing)
	}
}

func TestDiffLogicRejectsInvalidTargets(t *testing.T) {
	service, _ := newLogicTestService(t)
	if _, err := service.DiffLogicSource(logic.LayerPersonal, logic.LayerPersonal, "rules.lisp"); err == nil {
		t.Fatal("same-layer file diff: expected an error")
	}
	if _, err := service.DiffLogicSource(logic.LayerPersonal, logic.LayerProject, "../escape.lisp"); err == nil {
		t.Fatal("file diff with an invalid name: expected an error")
	}
	if _, err := service.DiffLogicDefinition(logic.LayerBuiltin, logic.LayerProject, ""); err == nil {
		t.Fatal("definition diff with an empty name: expected an error")
	}
}
