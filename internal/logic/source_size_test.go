package logic

import (
	"strings"
	"testing"
)

func TestValidateSourceSizeBoundary(t *testing.T) {
	if err := ValidateSourceSize(strings.Repeat("x", int(MaxSourceBytes))); err != nil {
		t.Fatalf("exact-size source rejected: %v", err)
	}
	if err := ValidateSourceSize(strings.Repeat("x", int(MaxSourceBytes+1))); err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("oversized source error = %v, want explicit limit", err)
	}
}

func TestLayerSkipsOversizedSourceAndLoadsOthers(t *testing.T) {
	project := t.TempDir()
	writeLisp(t, project, "boundary.lisp", sourceCommentOfSize(int(MaxSourceBytes)))
	writeLisp(t, project, "good.lisp", "(defn good [] 42)\n")
	writeLisp(t, project, "oversized.lisp", sourceCommentOfSize(int(MaxSourceBytes+1)))

	engine, issues := LoadWithDiagnostics(SourcesOptions{ProjectDir: project})
	if got, err := engine.Eval("(good)"); err != nil || got != "42" {
		t.Fatalf("good source after oversized file = %q, %v; want 42", got, err)
	}
	if len(issues) != 1 || issues[0].File != "oversized.lisp" || !strings.Contains(issues[0].Message, "exceeds limit") {
		t.Fatalf("oversized load issues = %+v, want file and limit", issues)
	}
	sources, listIssues := ListSources(SourcesOptions{ProjectDir: project})
	if len(listIssues) != 1 || listIssues[0].File != "oversized.lisp" {
		t.Fatalf("list issues = %+v", listIssues)
	}
	var boundary, oversized bool
	for _, source := range sources {
		boundary = boundary || source.Name == "boundary.lisp"
		oversized = oversized || source.Name == "oversized.lisp"
	}
	if !boundary || oversized {
		t.Fatalf("listed sources boundary=%v oversized=%v", boundary, oversized)
	}
}

func sourceCommentOfSize(size int) string {
	return "//" + strings.Repeat("x", size-3) + "\n"
}
