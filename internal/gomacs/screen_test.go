package gomacs

import (
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/alexript/tasking/internal/gomacs/term"
	"github.com/alexript/tasking/internal/gomacs/termutil"
)

func TestTCellScreenOriginClipAndWidgetBounds(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(40, 20)
	sim.Clear()
	sim.SetContent(1, 1, 'Z', nil, tcell.StyleDefault)
	sim.Show()

	s := NewTCellScreen(sim, 5, 3, 12, 6)
	if s == nil {
		t.Fatal("NewTCellScreen returned nil")
	}
	if w, h := s.Size(); w != 12 || h != 6 {
		t.Fatalf("Size = %dx%d, want widget 12x6 not screen 40x20", w, h)
	}
	SetScreen(s)
	t.Cleanup(func() { SetScreen(nil) })

	s.SetCell(0, 0, 'A', term.ColorDefault, term.ColorDefault)
	s.SetCell(11, 5, 'B', term.ColorDefault, term.ColorDefault)
	s.SetCell(12, 0, 'X', term.ColorDefault, term.ColorDefault)
	s.SetCell(-1, 0, 'X', term.ColorDefault, term.ColorDefault)
	s.SetCell(0, 6, 'X', term.ColorDefault, term.ColorDefault)
	termutil.Printstring("hi", 1, 1)
	row := &EditorRow{idx: 0, Data: "hello", Render: "hello", Size: 5}
	buf := &EditorBuffer{NumRows: 1, Rows: []*EditorRow{row}}
	row.Print(1, 2, 0, 0, 10, "hello", buf)
	s.Flush()

	wantCells := map[[2]int]rune{
		{5, 3}:  'A',
		{16, 8}: 'B',
		{6, 4}:  'h',
		{7, 4}:  'i',
		{6, 5}:  'h',
		{7, 5}:  'e',
		{8, 5}:  'l',
		{9, 5}:  'l',
		{10, 5}: 'o',
		{1, 1}:  'Z',
	}
	nonBlankFound := 0
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			ch, _, _, _ := sim.GetContent(x, y)
			if ch != 0 && ch != ' ' {
				nonBlankFound++
				want, ok := wantCells[[2]int{x, y}]
				if !ok || ch != want {
					t.Errorf("unexpected non-blank cell at (%d,%d) = %q, want %q (only inside widget origin 5,3 size 12x6 plus sentinel)", x, y, ch, want)
				}
			}
		}
	}
	if nonBlankFound != len(wantCells) {
		t.Fatalf("non-blank cells found = %d, expected %d", nonBlankFound, len(wantCells))
	}

	s.SetCursor(2, 1)
	if cx, cy, visible := sim.GetCursor(); cx != 7 || cy != 4 || !visible {
		t.Fatalf("cursor = (%d,%d,%v), want (7,4,true) mapped by origin (5,3)", cx, cy, visible)
	}

	s.SetClipRect(1, 1, 5, 3)
	s.SetCell(0, 0, 'Q', term.ColorDefault, term.ColorDefault)
	s.SetCell(1, 1, 'C', term.ColorDefault, term.ColorDefault)
	s.SetCursor(0, 0)
	s.Flush()
	if ch, _, _, _ := sim.GetContent(5, 3); ch != 'A' {
		t.Fatalf("write outside clip rect landed at (5,3): %q", ch)
	}
	if ch, _, _, _ := sim.GetContent(6, 4); ch != 'C' {
		t.Fatalf("write inside clip rect missing at (6,4): %q", ch)
	}
	if _, _, visible := sim.GetCursor(); visible {
		t.Fatal("cursor outside clip rect was not hidden")
	}

	s.Clear(term.ColorDefault, term.ColorDefault)
	s.Flush()
	if ch, _, _, _ := sim.GetContent(5, 3); ch != 'A' {
		t.Fatalf("Clear touched cell outside clip rect: %q", ch)
	}
	if ch, _, _, _ := sim.GetContent(6, 4); ch == 'C' {
		t.Fatal("Clear did not clear cell inside clip rect")
	}
	if ch, _, _, _ := sim.GetContent(1, 1); ch != 'Z' {
		t.Fatal("Clear touched cell outside widget region")
	}

	s.Resize(8, 4)
	if w, h := s.Size(); w != 8 || h != 4 {
		t.Fatalf("Resize size = %dx%d, want 8x4", w, h)
	}
	s.SetOrigin(20, 10)
	s.SetCell(0, 0, 'O', term.ColorDefault, term.ColorDefault)
	s.Flush()
	if ch, _, _, _ := sim.GetContent(20, 10); ch != 'O' {
		t.Fatal("SetOrigin move not reflected")
	}
}
