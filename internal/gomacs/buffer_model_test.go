package gomacs

import (
	"strings"
	"testing"
)

type mockHostBuffer struct {
	content  string
	saved    string
	dirty    bool
	line     int
	col      int
	setCalls int
	curCalls int
}

func (m *mockHostBuffer) hooks() BufferHooks {
	return BufferHooks{
		GetContent:      func() string { return m.content },
		SetContent:      func(s string) { m.setCalls++; m.content = s },
		GetCursor:       func() (int, int) { return m.line, m.col },
		SetCursor:       func(l, c int) { m.curCalls++; m.line, m.col = l, c },
		GetSavedContent: func() string { return m.saved },
		SetDirty:        func(d bool) { m.dirty = d },
	}
}

func TestEditorBufferTextRoundTripExact(t *testing.T) {
	for _, text := range []string{"", "one", "one\n", "one\n\nthree", "a\nb\nc\n", "строка один\nстрока два\n"} {
		buf := NewTextBuffer("test.lisp", text)
		if got := buf.TextContent(); got != text {
			t.Fatalf("round trip = %q, want %q", got, text)
		}
		wantLines := strings.Count(text, "\n") + 1
		if buf.LineCount() != wantLines {
			t.Fatalf("LineCount = %d, want %d for %q", buf.LineCount(), wantLines, text)
		}
	}
}

func TestEditorBufferCursorUTF8Clamp(t *testing.T) {
	buf := NewTextBuffer("u.lisp", "абвг\nстрока два\n")
	// Line 0: "абвг" = 8 bytes; byte 3 is mid-rune (bytes 2..3 is 'б' rune).
	buf.SetCursorPosition(0, 3)
	line, col := buf.CursorPosition()
	if line != 0 || col != 2 {
		t.Fatalf("clamped cursor = (%d,%d), want (0,2)", line, col)
	}
	buf.SetCursorPosition(99, 999)
	if line, _ := buf.CursorPosition(); line != 2 {
		t.Fatalf("clamped line = %d, want 2 (trailing empty line row)", line)
	}
}

func TestBufferBridgeTwoWayHooksSync(t *testing.T) {
	host := &mockHostBuffer{content: "line1\nline2\n", saved: "line1\nline2\n", line: 1, col: 3}
	br := NewBufferBridge("k1", nil, host.hooks())
	if br.Buffer().TextContent() != host.content || br.Dirty() || host.dirty {
		t.Fatalf("initial bridge sync failed: dirty=%v", br.Dirty())
	}

	// Host -> gomacs via hooks only: zero Set* calls on host.
	br.SyncFromTarget()
	if host.setCalls != 0 || host.curCalls != 0 {
		t.Fatalf("SyncFromTarget called host setters: set=%d cur=%d", host.setCalls, host.curCalls)
	}
	if br.Buffer().TextContent() != host.content {
		t.Fatal("gomacs buffer content mismatch")
	}

	// Edit on gomacs side and push to host.
	br.Buffer().SetTextContent("edited1\nedited2\n")
	br.Buffer().SetCursorPosition(1, 4)
	br.SyncFromBuffer()
	if host.content != "edited1\nedited2\n" || !host.dirty || !br.Dirty() {
		t.Fatalf("after gomacs->host edit: content=%q dirty=%v bridgeDirty=%v", host.content, host.dirty, br.Dirty())
	}
	if host.line != 1 || host.col != 4 || host.setCalls != 1 || host.curCalls != 1 {
		t.Fatalf("cursor hooks not propagated: host=(%d,%d) setCalls=%d curCalls=%d", host.line, host.col, host.setCalls, host.curCalls)
	}

	// External reload of saved baseline clears dirty via SetDirty hook.
	host.saved = host.content
	br.SetSavedBaseline(host.saved)
	if br.Dirty() || host.dirty {
		t.Fatal("SetSavedBaseline did not clear dirty")
	}
}

func TestBufferManagerMultiBufferAndTabReconcile(t *testing.T) {
	m := NewBufferManager()
	hooksA := (&mockHostBuffer{content: "A1\nA2\n", saved: "A1\nA2\n", line: 1, col: 1}).hooks()
	hooksB := (&mockHostBuffer{content: "B1", saved: "B1", line: 0, col: 1}).hooks()
	hooksC := (&mockHostBuffer{content: "C1", saved: "C1", line: 0, col: 0}).hooks()

	brA := m.OpenBuffer("a", hooksA)
	m.OpenBuffer("b", hooksB)
	m.OpenBuffer("c", hooksC)
	brA.Buffer().SetCursorPosition(1, 2)
	if !m.Activate("b") || m.Activate("missing") {
		t.Fatal("Activate returned wrong result")
	}
	// Switching active keys does not clobber per-buffer gomacs cursors.
	brC := m.Bridge("c")
	brC.Buffer().SetCursorPosition(0, 1)
	m.Activate("a")
	if line, col := brA.Buffer().CursorPosition(); line != 1 || col != 2 {
		t.Fatalf("bridge A cursor clobbered = (%d,%d), want (1,2)", line, col)
	}
	if m.Active() != brA || m.ActiveKey() != "a" {
		t.Fatal("Active bridge mismatch")
	}

	// Reconcile drops "b", reorders to [c, a] and keeps existing pointers.
	m.ReconcileOrder([]string{"c", "a", "a"})
	keys := m.Keys()
	if len(keys) != 2 || keys[0] != "c" || keys[1] != "a" {
		t.Fatalf("reconciled keys = %v, want [c a]", keys)
	}
	if m.Bridge("b") != nil || m.Len() != 2 {
		t.Fatal("dropped key b still present")
	}
	if m.Bridge("a") != brA || m.Bridge("c") != brC {
		t.Fatal("ReconcileOrder replaced retained bridge pointers")
	}
	if line, col := brA.Buffer().CursorPosition(); line != 1 || col != 2 {
		t.Fatalf("cursor lost during reconcile = (%d,%d)", line, col)
	}
}
