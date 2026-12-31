package termutil

import (
	"testing"

	"github.com/alexript/tasking/internal/gomacs/term"
)

func TestParseTermboxEventMappings(t *testing.T) {
	cases := []struct {
		ev   term.Event
		want string
	}{
		{term.Event{Type: term.EventKey, Key: term.KeyEnter}, "RET"},
		{term.Event{Type: term.EventKey, Key: term.KeyEnter, Mod: term.ModAlt}, "M-RET"},
		{term.Event{Type: term.EventKey, Key: 3}, "C-c"},
		{term.Event{Type: term.EventKey, Key: term.KeyCtrlUnderscore}, "C-_"},
		{term.Event{Type: term.EventKey, Key: term.KeyCtrlUnderscore, Mod: term.ModAlt}, "C-M-_"},
		{term.Event{Type: term.EventKey, Key: term.KeyCtrlSpace, Mod: term.ModAlt}, "C-M-@"},
		{term.Event{Type: term.EventKey, Key: term.KeySpace}, " "},
		{term.Event{Type: term.EventKey, Key: term.KeySpace, Mod: term.ModAlt}, "M-SPC"},
		{term.Event{Type: term.EventKey, Key: term.KeyArrowLeft}, "LEFT"},
		{term.Event{Type: term.EventKey, Key: term.KeyBackspace2}, "DEL"},
		{term.Event{Type: term.EventKey, Key: term.KeyEsc}, "ESC"},
		{term.Event{Type: term.EventKey, Key: term.KeyF1}, "f1"},
		{term.Event{Type: term.EventKey, Key: term.KeyF12}, "f12"},
		{term.Event{Type: term.EventKey, Key: term.KeyF1, Mod: term.ModAlt}, "M-f1"},
		{term.Event{Type: term.EventKey, Ch: 'x', Mod: term.ModAlt}, "M-x"},
		{term.Event{Type: term.EventKey, Ch: 'я'}, "я"},
	}
	for _, tc := range cases {
		if got := ParseTermboxEvent(tc.ev); got != tc.want {
			t.Errorf("ParseTermboxEvent(%+v) = %q, want %q", tc.ev, got, tc.want)
		}
	}
}

func TestWidthAndWordCharacterHelpers(t *testing.T) {
	if !WordCharacter('a') || !WordCharacter('_') || !WordCharacter('7') || !WordCharacter('я') || WordCharacter(' ') {
		t.Fatal("WordCharacter classification wrong")
	}
	if Runewidth('a') != 1 || Runewidth('界') != 2 || Runewidth('\n') != 2 || Runewidth(0x7F) != 2 {
		t.Fatalf("Runewidth values: a=%d cjk=%d nl=%d", Runewidth('a'), Runewidth('界'), Runewidth('\n'))
	}
	if RunewidthStr("a界") != 3 {
		t.Fatalf("RunewidthStr = %d, want 3", RunewidthStr("a界"))
	}
	if !IsControl('\n') || IsControl('a') {
		t.Fatal("IsControl wrong")
	}
}

func TestPrintHelpersOnLocalTermBuffer(t *testing.T) {
	mem := term.NewMemoryScreen(30, 5)
	SetScreen(mem)
	t.Cleanup(func() { SetScreen(nil) })
	mem.Clear(term.ColorDefault, term.ColorDefault)
	Printstring("ab界", 0, 0)
	if mem.CellAt(0, 0).Ch != 'a' || mem.CellAt(1, 0).Ch != 'b' || mem.CellAt(2, 0).Ch != '界' {
		t.Fatalf("Printstring cells = %+v %+v %+v", mem.CellAt(0, 0), mem.CellAt(1, 0), mem.CellAt(2, 0))
	}
	PrintRune(5, 0, 1, term.ColorRed)
	if mem.CellAt(5, 0).Ch != '^' || mem.CellAt(6, 0).Ch != 'A' {
		t.Fatalf("control rune rendering = %+v %+v", mem.CellAt(5, 0), mem.CellAt(6, 0))
	}
	PrintRune(7, 0, 0x7F, term.ColorRed)
	if mem.CellAt(7, 0).Ch != '�' {
		t.Fatalf("invalid control rune cell = %+v", mem.CellAt(7, 0))
	}
	PrintstringColored(term.AttrReverse, "R", 9, 1)
	if mem.CellAt(9, 1).Fg != term.AttrReverse {
		t.Fatal("PrintstringColored fg missing")
	}
	ClearLine(30, 0)
	if mem.CellAt(0, 0).Ch != ' ' || mem.CellAt(1, 0).Ch != ' ' {
		t.Fatal("ClearLine did not blank cells")
	}
	if s, off := trimString("abcd", 2); s != "cd" || off != 2 {
		t.Fatalf("trimString = %q, %d", s, off)
	}
	if s, _ := trimString("abcd", 10); s != "" {
		t.Fatalf("trimString overflow = %q", s)
	}
}

func TestPromptsConsumeQueuedEvents(t *testing.T) {
	mem := term.NewMemoryScreen(80, 24)
	SetScreen(mem)
	t.Cleanup(func() { SetScreen(nil) })
	term.PostEvent(term.Event{Type: term.EventKey, Ch: 'y'})
	if !YesNo("Continue?", nil) {
		t.Fatal("YesNo with y returned false")
	}

	term.PostEvent(term.Event{Type: term.EventKey, Key: 7})
	if _, err := YesNoCancel("Cancel?", nil); err == nil {
		t.Fatal("YesNoCancel with C-g expected error")
	}

	term.PostEvent(term.Event{Type: term.EventKey, Ch: 'n'})
	term.PostEvent(term.Event{Type: term.EventKey, Ch: 'x'})
	if got := PressKey("Pick", nil, "x"); got != "x" {
		t.Fatalf("PressKey = %q, want x", got)
	}

	term.PostEvent(term.Event{Type: term.EventKey, Key: term.KeyArrowDown})
	term.PostEvent(term.Event{Type: term.EventKey, Key: term.KeyEnter})
	if idx := ChoiceIndex("Pick", []string{"one", "two", "three"}, 0); idx != 1 {
		t.Fatalf("ChoiceIndex = %d, want 1", idx)
	}

	term.PostEvent(term.Event{Type: term.EventKey, Ch: 'Z'})
	if got := GetRawChar(nil); got != "Z" {
		t.Fatalf("GetRawChar = %q, want Z", got)
	}
	term.PostEvent(term.Event{Type: term.EventKey, Ch: 'q'})
	DisplayScreenMessage("hello\nworld")
}
