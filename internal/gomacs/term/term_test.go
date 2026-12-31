package term

import "testing"

func TestMemoryScreenCellBoundsAndClear(t *testing.T) {
	var s Screen = NewMemoryScreen(10, 4)
	mem := s.(*MemoryScreen)
	mem.SetCell(2, 1, 'x', ColorBlue, ColorDefault)
	if got := mem.CellAt(2, 1); got.Ch != 'x' || got.Fg != ColorBlue {
		t.Fatalf("cell = %+v", got)
	}
	mem.SetCell(-1, 0, 'y', ColorRed, ColorDefault)
	mem.SetCell(10, 0, 'y', ColorRed, ColorDefault)
	mem.SetCell(0, -1, 'y', ColorRed, ColorDefault)
	mem.SetCell(0, 4, 'y', ColorRed, ColorDefault)
	if mem.CellAt(-1, 0).Ch != 0 || mem.CellAt(10, 0).Ch != 0 {
		t.Fatal("out-of-bounds cell was stored")
	}
	if w, h := s.Size(); w != 10 || h != 4 {
		t.Fatalf("size = %dx%d", w, h)
	}
	s.Clear(ColorDefault, ColorDefault)
	if mem.CellAt(2, 1).Ch != 0 {
		t.Fatal("Clear did not reset cells")
	}
}

func TestMemoryScreenCursorAndEventQueue(t *testing.T) {
	s := NewMemoryScreen(20, 5)
	s.SetCursor(3, 2)
	if x, y, hidden := s.Cursor(); x != 3 || y != 2 || hidden {
		t.Fatalf("cursor = %d,%d hidden=%v", x, y, hidden)
	}
	s.HideCursor()
	if _, _, hidden := s.Cursor(); !hidden {
		t.Fatal("HideCursor did not hide cursor")
	}

	SetInputMode(InputAlt | InputMouse)
	if InputModeValue() != InputAlt|InputMouse {
		t.Fatal("input mode mismatch")
	}
	for _, ev := range []Event{{Type: EventKey, Ch: 'a'}, {Type: EventResize, Width: 120, Height: 40}} {
		PostEvent(ev)
	}
	if ev, ok := TryPollEvent(); !ok || ev.Ch != 'a' {
		t.Fatalf("first event = %+v ok=%v", ev, ok)
	}
	if ev := PollEvent(); ev.Type != EventResize || ev.Width != 120 {
		t.Fatalf("second event = %+v", ev)
	}
	if _, ok := TryPollEvent(); ok {
		t.Fatal("empty queue returned event")
	}
}
