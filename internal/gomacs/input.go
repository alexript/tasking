package gomacs

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/gomacs/term"
	termutil "github.com/alexript/tasking/internal/gomacs/termutil"
)

func InitTerm() {
	if err := term.Init(); err != nil {
		panic(err)
	}
	term.SetInputMode(term.InputAlt | term.InputMouse)
}

func editorGetKey() string {
	return DefaultInputMachine().PromptKeySync("", nil, false, false)
}

func editorGetKeyNoRefresh() string {
	return DefaultInputMachine().PromptKeySync("", nil, false, true)
}

// PromptWithCallback prompts the user on the minibuffer, calling callback on
// each editing key. Driven through the non-blocking input state machine.
func PromptWithCallback(prompt string, refresh func(int, int), callback func(string, string)) string {
	if callback == nil {
		return DynamicPromptWithCallback(prompt, refresh, nil)
	}
	return DynamicPromptWithCallback(prompt, refresh, func(a, b string) string {
		callback(a, b)
		return a
	})
}

func DynamicPromptWithCallback(prompt string, refresh func(int, int), callback func(string, string) string) string {
	return EditDynamicWithCallback("", prompt, refresh, callback)
}

func EditDynamicWithCallback(defval, prompt string, refresh func(int, int), callback func(string, string) string) string {
	return DefaultInputMachine().PromptMinibufferSync(defval, prompt, refresh, callback)
}

func editorPrompt(prompt string, callback func(string, string)) string {
	ret := PromptWithCallback(prompt, func(int, int) { editorRefreshScreen() }, callback)
	Global.Input = ret
	return ret
}

func tabCompletedEditorPrompt(prompt string, getCandidates func(string) []string) string {
	var lastQuery string
	var candidates []string
	choice := -1
	callback := func(query, key string) string {
		if key == "TAB" || key == "C-i" {
			query = strings.ReplaceAll(query, "\t", "")
			if getCandidates == nil {
				return query
			}
			if query != lastQuery || len(candidates) == 0 {
				candidates = getCandidates(query)
				choice = -1
			}
			switch len(candidates) {
			case 0:
				lastQuery = query
				return query
			case 1:
				choice = 0
				lastQuery = candidates[0]
				return candidates[0]
			default:
				choice = (choice + 1) % len(candidates)
				lastQuery = candidates[choice]
				return candidates[choice]
			}
		}
		lastQuery = ""
		candidates = nil
		choice = -1
		return query
	}
	return DynamicPromptWithCallback(prompt, func(int, int) { editorRefreshScreen() }, callback)
}

func editorChoiceIndex(title string, choices []string, def int) int {
	return DefaultInputMachine().PromptChoiceSync(title, choices, def)
}

func showMessages(mesgs ...string) {
	DefaultInputMachine().ShowMessagesSync(mesgs...)
}

func ParseTermboxEvent(ev term.Event) string {
	return termutil.ParseTermboxEvent(ev)
}

func ParseMouseEvent(ev term.Event) string {
	var mousestr string
	switch ev.Key {
	case term.MouseLeft:
		mousestr = "mouse1"
	case term.MouseMiddle:
		mousestr = "mouse2"
	case term.MouseRight:
		mousestr = "mouse3"
	case term.MouseRelease:
		mousestr = "up-mouse"
	case term.MouseWheelUp:
		mousestr = "mouse4"
	case term.MouseWheelDown:
		mousestr = "mouse5"
	}
	return fmt.Sprintf("<%s %d %d>", mousestr, ev.MouseX, ev.MouseY)
}

func editorYesNoPrompt(p string, noallowcancel bool) (bool, error) {
	return DefaultInputMachine().PromptYesNoSync(p, !noallowcancel)
}

func editorPressKey(p string, keys ...string) string {
	return DefaultInputMachine().PromptKeySync(p, keys, false, false)
}

func GetRawChar() string {
	return DefaultInputMachine().PromptKeySync("", nil, true, true)
}

func InsertRaw() {
	if Global.CurrentB.hasMode("no-self-insert-mode") {
		Global.Input = "Can't insert right now"
		return
	}
	editorInsertStr(GetRawChar())
}

func zapToChar() {
	if Global.CurrentB.cy == Global.CurrentB.NumRows {
		Global.Input = "End of buffer"
		return
	}
	Global.Input = "Zap to char: "
	editorRefreshScreen()
	chars := GetRawChar()
	Global.Input += chars
	zapru, size := utf8.DecodeLastRuneInString(chars)
	for _, row := range Global.CurrentB.Rows[Global.CurrentB.cy:] {
		thisrow := row.idx == Global.CurrentB.cy
		for in, ru := range row.Data {
			if ru == zapru && !(thisrow && in < Global.CurrentB.cx) {
				Global.Clipboard = bufKillRegion(Global.CurrentB, Global.CurrentB.cx, in+size, Global.CurrentB.cy, row.idx)
				return
			}
		}
	}
	Global.Input = "Search failed: " + chars
}
