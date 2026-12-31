// Package termutil provides the key parsing and text rendering helpers used by
// gomacs, adapted from github.com/japanoise/termbox-util (MIT license, see
// LICENSE in this directory) onto the local term package instead of termbox.
package termutil

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"

	"github.com/alexript/tasking/internal/gomacs/term"
)

var outputScreen struct {
	sync.RWMutex
	s term.Screen
}

func init() {
	outputScreen.s = term.NewMemoryScreen(80, 24)
}

// SetScreen sets the screen used by Printstring/PrintRune and prompt helpers.
func SetScreen(s term.Screen) {
	if s == nil {
		return
	}
	outputScreen.Lock()
	outputScreen.s = s
	outputScreen.Unlock()
}

// Screen returns the screen currently used by termutil helpers.
func Screen() term.Screen {
	outputScreen.RLock()
	defer outputScreen.RUnlock()
	return outputScreen.s
}

func WordCharacter(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c == '_') || c > 127
}

func ClearLine(sx, y int) {
	for i := 0; i < sx; i++ {
		Screen().SetCell(i, y, ' ', term.ColorDefault, term.ColorDefault)
	}
}

func Runewidth(ru rune) int {
	if IsControl(ru) {
		return 2
	} else if ' ' <= ru && ru <= '~' {
		return 1
	}
	rw := runewidth.RuneWidth(ru)
	if rw <= 0 {
		return 1
	}
	return rw
}

func IsControl(ru rune) bool {
	return unicode.IsControl(ru) || !utf8.ValidRune(ru)
}

func RunewidthStr(s string) int {
	ret := 0
	for _, ru := range s {
		ret += Runewidth(ru)
	}
	return ret
}

func PrintRune(x, y int, ru rune, col term.Attribute) {
	PrintRuneBgFg(x, y, ru, col, term.ColorDefault)
}

func PrintRuneBgFg(x, y int, ru rune, fg, bg term.Attribute) {
	if IsControl(ru) {
		if ru <= rune(26) {
			Screen().SetCell(x, y, '^', fg|term.AttrReverse, bg)
			Screen().SetCell(x+1, y, '@'+ru, fg|term.AttrReverse, bg)
		} else {
			Screen().SetCell(x, y, '�', fg, bg)
		}
	} else {
		Screen().SetCell(x, y, ru, fg, bg)
	}
}

func Printstring(s string, x, y int) {
	PrintStringFgBg(x, y, s, term.ColorDefault, term.ColorDefault)
}

func PrintstringColored(color term.Attribute, s string, x, y int) {
	PrintStringFgBg(x, y, s, color, term.ColorDefault)
}

func PrintStringFgBg(x, y int, s string, fg, bg term.Attribute) {
	i := 0
	for _, ru := range s {
		PrintRuneBgFg(x+i, y, ru, fg, bg)
		i += Runewidth(ru)
	}
}

func trimString(s string, coloff int) (string, int) {
	if coloff == 0 {
		return s, 0
	}
	sr := []rune(s)
	if coloff < len(sr) {
		ret := string(sr[coloff:])
		return ret, strings.Index(s, ret)
	}
	return "", 0
}

func ParseTermboxEvent(ev term.Event) string {
	if ev.Ch == 0 {
		prefix := ""
		if ev.Mod == term.ModAlt {
			prefix = "M-"
		}
		switch ev.Key {
		case term.KeyBackspace2:
			return prefix + "DEL"
		case term.KeyTab:
			return prefix + "TAB"
		case term.KeyEnter:
			return prefix + "RET"
		case term.KeyArrowDown:
			return prefix + "DOWN"
		case term.KeyArrowUp:
			return prefix + "UP"
		case term.KeyArrowLeft:
			return prefix + "LEFT"
		case term.KeyArrowRight:
			return prefix + "RIGHT"
		case term.KeyPgdn:
			return prefix + "next"
		case term.KeyPgup:
			return prefix + "prior"
		case term.KeyHome:
			return prefix + "Home"
		case term.KeyEnd:
			return prefix + "End"
		case term.KeyDelete:
			return prefix + "deletechar"
		case term.KeyInsert:
			return prefix + "insert"
		case term.KeyEsc:
			return prefix + "ESC"
		case term.KeyCtrlUnderscore:
			if ev.Mod == term.ModAlt {
				return "C-M-_"
			}
			return "C-_"
		case term.KeyCtrlSpace:
			if ev.Mod == term.ModAlt {
				return "C-M-@"
			}
			return "C-@"
		case term.KeySpace:
			if ev.Mod == term.ModAlt {
				return "M-SPC"
			}
			return " "
		}
		if ev.Key <= 0x1A {
			if ev.Mod == term.ModAlt {
				return fmt.Sprintf("C-M-%c", 96+ev.Key)
			}
			return fmt.Sprintf("C-%c", 96+ev.Key)
		} else if ev.Key <= term.KeyF1 && ev.Key >= term.KeyF12 {
			if ev.Mod == term.ModAlt {
				return fmt.Sprintf("M-f%d", 1+(term.KeyF1-ev.Key))
			}
			return fmt.Sprintf("f%d", 1+(term.KeyF1-ev.Key))
		}
	} else if ev.Mod == term.ModAlt {
		return fmt.Sprintf("M-%c", ev.Ch)
	}
	return string(ev.Ch)
}

func GetRawChar(refresh func(int, int)) string {
	for {
		ev := term.PollEvent()
		switch ev.Type {
		case term.EventKey:
			if ev.Ch != 0 {
				return string(ev.Ch)
			}
			return ParseTermboxEvent(ev)
		case term.EventResize:
			if refresh != nil {
				refresh(Screen().Size())
			}
		}
	}
}

func ChoiceIndex(title string, choices []string, def int) int {
	selection := def
	nc := len(choices) - 1
	if selection < 0 || selection > nc {
		selection = 0
	}
	offset := 0
	cx := 0
	for {
		sx, sy := Screen().Size()
		Screen().HideCursor()
		Screen().Clear(term.ColorDefault, term.ColorDefault)
		Printstring(title, 0, 0)
		for selection < offset {
			offset -= 5
			if offset < 0 {
				offset = 0
			}
		}
		for selection-offset >= sy-1 {
			offset += 5
			if offset >= nc {
				offset = nc
			}
		}
		for i, s := range choices[offset:] {
			ts, _ := trimString(s, cx)
			Printstring(ts, 3, i+1)
			if cx > 0 {
				Printstring("←", 2, i+1)
			}
		}
		Printstring(">", 1, (selection+1)-offset)
		_ = sx
		Screen().Flush()
		ev := term.PollEvent()
		if ev.Type != term.EventKey {
			continue
		}
		switch ParseTermboxEvent(ev) {
		case "C-v", "next":
			selection += sy - 5
			if selection >= len(choices) {
				selection = len(choices) - 1
			}
		case "M-v", "prior":
			selection -= sy - 5
			if selection < 0 {
				selection = 0
			}
		case "C-c", "C-g":
			return def
		case "UP", "C-p":
			if selection > 0 {
				selection--
			}
		case "DOWN", "C-n":
			if selection < len(choices)-1 {
				selection++
			}
		case "LEFT", "C-b":
			if cx > 0 {
				cx--
			}
		case "RIGHT", "C-f":
			cx++
		case "C-a", "Home":
			cx = 0
		case "M-<":
			selection = 0
		case "M->":
			selection = len(choices) - 1
		case "RET":
			return selection
		}
	}
}

func YesNo(p string, refresh func(int, int)) bool {
	ret, _ := yesNoChoice(p, false, refresh)
	return ret
}

func YesNoCancel(p string, refresh func(int, int)) (bool, error) {
	return yesNoChoice(p, true, refresh)
}

func PressKey(p string, refresh func(int, int), keys ...string) string {
	pm := p + " ("
	for i, key := range keys {
		if i != 0 {
			pm += "/"
		}
		pm += key
	}
	pm += ")"
	plen := utf8.RuneCountInString(pm) + 1
	x, y := Screen().Size()
	if refresh != nil {
		refresh(x, y)
	}
	ClearLine(x, y-1)
	Printstring(pm, 0, y-1)
	Screen().SetCursor(plen, y-1)
	Screen().Flush()
	for {
		ev := term.PollEvent()
		if ev.Type == term.EventResize {
			x, y = Screen().Size()
			if refresh != nil {
				refresh(x, y)
			}
			ClearLine(x, y-1)
			Printstring(pm, 0, y-1)
			Screen().SetCursor(plen, y-1)
			Screen().Flush()
		} else if ev.Type == term.EventKey {
			pressedkey := ParseTermboxEvent(ev)
			for _, key := range keys {
				if key == pressedkey {
					return key
				}
			}
		}
	}
}

func yesNoChoice(p string, allowcancel bool, refresh func(int, int)) (bool, error) {
	if allowcancel {
		key := PressKey(p, refresh, "y", "n", "C-g")
		switch key {
		case "y":
			return true, nil
		case "n":
			return false, nil
		case "C-g", "C-c":
			return false, errors.New("user cancelled")
		}
	}
	key := PressKey(p, refresh, "y", "n")
	return key == "y", nil
}

type lessRow struct {
	data string
}

func DisplayScreenMessage(messages ...string) {
	Screen().HideCursor()
	rows := make([]lessRow, 0)
	for _, msg := range messages {
		for _, s := range strings.Split(msg, "\n") {
			rows = append(rows, lessRow{strings.ReplaceAll(s, "\t", "        ")})
		}
	}
	numrows := len(rows)
	cy, cx := 0, 0
	for {
		Screen().Clear(term.ColorDefault, term.ColorDefault)
		sx, sy := Screen().Size()
		if sy > numrows {
			cy = 0
		}
		for i := 0; i < sy-1; i++ {
			ri := cy + i
			if ri >= 0 && ri < numrows {
				ts, _ := trimString(rows[ri].data, cx)
				Printstring(ts, 0, i)
			}
		}
		for i := 0; i < sx; i++ {
			PrintRune(i, sy-1, ' ', term.AttrReverse)
		}
		PrintstringColored(term.AttrReverse, "^C, ^G, q to quit. Arrow keys/Vi keys/Emacs keys to move.", 0, sy-1)
		Screen().Flush()

		ev := term.PollEvent()
		if ev.Type != term.EventKey {
			continue
		}
		switch ParseTermboxEvent(ev) {
		case "q", "C-c", "C-g", "RET":
			return
		case "DOWN", "j", "C-n":
			if cy < numrows+1-sy {
				cy++
			}
		case "UP", "k", "C-p":
			if cy > 0 {
				cy--
			}
		case "Home", "C-a":
			cx = 0
		case "LEFT", "h", "C-b":
			if cx > 0 {
				cx--
			}
		case "RIGHT", "l", "C-f":
			cx++
		case "next", "C-v":
			cy += sy - 2
			if cy > numrows+1-sy {
				cy = numrows + 1 - sy
			}
		case "prior", "M-v":
			cy -= sy - 2
			if cy < 0 {
				cy = 0
			}
		case "g", "M-<":
			cy = 0
		case "G", "M->":
			cy = numrows + 1 - sy
			if cy < 0 {
				cy = 0
			}
		}
	}
}
