package term

import "testing"

func TestTermCellBufferBoundsAndClear(t *testing.T) {
	if err := Init(); err != nil {
		t.Fatal(err)
	}
	defer Close()
	SetSize(10, 4)
	SetCell(2, 1, 'x', ColorBlue, ColorDefault)
	if got := CellAt(2, 1); got.Ch != 'x' || got.Fg != ColorBlue {
		t.Fatalf("cell = %+v", got)
	}
	SetCell(-1, 0, 'y', ColorRed, ColorDefault)
	SetCell(10, 0, 'y', ColorRed, ColorDefault)
	SetCell(0, -1, 'y', ColorRed, ColorDefault)
	SetCell(0, 4, 'y', ColorRed, ColorDefault)
	if CellAt(-1, 0).Ch != 0 || CellAt(10, 0).Ch != 0 {
		t.Fatal("out-of-bounds cell was stored")
	}
	if w, h := Size(); w != 10 || h != 4 {
		t.Fatalf("size = %dx%d", w, h)
	}
	Clear(ColorDefault, ColorDefault)
	if CellAt(2, 1).Ch != 0 {
		t.Fatal("Clear did not reset cells")
	}
	SetCell(99, 99, 'z', ColorRed, ColorDefault)
}

func TestTermCursorModeAndEventQueue(t *testing.T) {
	SetInputMode(InputAlt | InputMouse)
	if InputModeValue() != InputAlt|InputMouse {
		t.Fatal("input mode mismatch")
	}
	SetCursor(3, 2)
	if x, y, hidden := Cursor(); x != 3 || y != 2 || hidden {
		t.Fatalf("cursor = %d,%d hidden=%v", x, y, hidden)
	}
	HideCursor()
	if _, _, hidden := Cursor(); !hidden {
		t.Fatal("HideCursor did not hide cursor")
	}

	for _, ev := range []Event{
		{Type: EventKey, Ch: 'a'},
		{Type: EventResize, Width: 120, Height: 40},
	} {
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
