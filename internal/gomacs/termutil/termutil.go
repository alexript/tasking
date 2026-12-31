// Package termutil provides the key parsing and text rendering helpers used by
// gomacs, adapted from github.com/japanoise/termbox-util (MIT license, see
// LICENSE in this directory) onto the local term package instead of termbox.
package termutil

import (
	"fmt"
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

func ParseTermboxEvent(ev term.Event) string {
	if ev.Ch == 0 {
		prefix := ""
		if ev.Mod&term.ModAlt != 0 {
			prefix = "M-"
		}
		if ev.Mod&term.ModCtrl != 0 {
			prefix = "C-" + prefix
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
			if ev.Mod&term.ModAlt != 0 {
				return "C-M-_"
			}
			return "C-_"
		case term.KeyCtrlSpace:
			if ev.Mod&term.ModAlt != 0 {
				return "C-M-@"
			}
			return "C-@"
		case term.KeySpace:
			if ev.Mod&term.ModAlt != 0 {
				return "M-SPC"
			}
			return " "
		}
		if ev.Key <= 0x1A {
			if ev.Mod&term.ModAlt != 0 {
				return fmt.Sprintf("C-M-%c", 96+ev.Key)
			}
			return fmt.Sprintf("C-%c", 96+ev.Key)
		} else if ev.Key <= term.KeyF1 && ev.Key >= term.KeyF12 {
			if prefix != "" {
				return prefix + fmt.Sprintf("f%d", 1+(term.KeyF1-ev.Key))
			}
			return fmt.Sprintf("f%d", 1+(term.KeyF1-ev.Key))
		}
	} else {
		prefix := ""
		if ev.Mod&term.ModAlt != 0 {
			prefix = "M-"
		}
		if ev.Mod&term.ModCtrl != 0 {
			prefix = "C-" + prefix
		}
		if prefix != "" {
			return prefix + string(ev.Ch)
		}
	}
	return string(ev.Ch)
}
