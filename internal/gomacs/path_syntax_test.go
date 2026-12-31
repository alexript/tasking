package gomacs

import (
	"path/filepath"
	"testing"
)

func TestExpandHomeAndAbsPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	got, err := expandHome("~/notes/a.lisp")
	if err != nil || got != filepath.Join(home, "notes/a.lisp") {
		t.Fatalf("expandHome = %q, %v", got, err)
	}
	if plain, _ := expandHome("relative.lisp"); plain != "relative.lisp" {
		t.Fatalf("relative path changed: %q", plain)
	}
	abs, err := AbsPath(filepath.Join(home, "direct.lisp"))
	if err != nil || abs != filepath.Join(home, "direct.lisp") {
		t.Fatalf("AbsPath = %q, %v", abs, err)
	}
}

func TestDetectSyntaxFileType(t *testing.T) {
	cases := map[string]string{
		"foo.lisp": "lisp",
		"bar.lsp":  "lisp",
		"init.el":  "lisp",
		"rc.zy":    "zygomys",
		"README":   "",
	}
	for in, want := range cases {
		if got := detectSyntaxFileType(in); got != want {
			t.Errorf("detectSyntaxFileType(%q) = %q, want %q", in, got, want)
		}
	}
	buf := &EditorBuffer{Filename: "test.lisp", Rows: []*EditorRow{{}}, NumRows: 1}
	editorSelectSyntaxHighlight(buf, nil)
	if buf.MajorMode != "lisp" || buf.Highlighter == nil {
		t.Fatalf("lisp buffer highlight selection = mode %q highlighter=%v", buf.MajorMode, buf.Highlighter)
	}
	buf2 := &EditorBuffer{Filename: "plain.txt"}
	editorSelectSyntaxHighlight(buf2, nil)
	if buf2.MajorMode != "Unknown" || buf2.Highlighter != nil {
		t.Fatalf("plain text mode = %q", buf2.MajorMode)
	}
}
