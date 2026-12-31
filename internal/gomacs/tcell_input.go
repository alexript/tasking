package gomacs

import (
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/alexript/tasking/internal/gomacs/term"
)

// TCellToTermEvent converts a tcell.EventKey to the local term.Event form with
// term.Key enum codes and modifier semantics preserved. Ctrl letters encode
// into term.Key 0x01..0x1A with Ch=0 (so ParseTermboxEvent yields C-...), while
// Alt and Meta modifiers both map to Meta (term.ModAlt).
func TCellToTermEvent(ev *tcell.EventKey) term.Event {
	out := term.Event{Type: term.EventKey}
	if ev == nil {
		return out
	}
	mods := ev.Modifiers()
	if mods&(tcell.ModAlt|tcell.ModMeta) != 0 {
		out.Mod |= term.ModAlt
	}
	ctrl := mods&tcell.ModCtrl != 0
	if mods&tcell.ModShift != 0 {
		out.Mod |= term.ModShift
	}

	k := ev.Key()
	ctrlInKey := false
	switch {
	case k >= tcell.KeyCtrlA && k <= tcell.KeyCtrlZ:
		out.Key = term.KeyCtrlA + term.Key(k-tcell.KeyCtrlA)
		out.Ch = 0
		ctrlInKey = true
	case k == tcell.KeyCtrlSpace:
		out.Key = term.KeyCtrlSpace
		out.Ch = 0
		ctrlInKey = true
	case k >= tcell.KeyCtrlLeftSq && k <= tcell.KeyCtrlUnderscore:
		out.Key = term.Key(0x1B) + term.Key(k-tcell.KeyCtrlLeftSq)
		out.Ch = 0
		ctrlInKey = true
	case k == tcell.KeyRune:
		r := ev.Rune()
		if ctrl {
			lr := unicode.ToLower(r)
			if lr >= 'a' && lr <= 'z' {
				out.Key = term.Key(lr-'a') + 1
				out.Ch = 0
				ctrlInKey = true
			} else if r == ' ' || r == '@' {
				out.Key = term.KeyCtrlSpace
				out.Ch = 0
				ctrlInKey = true
			} else {
				out.Ch = r
			}
		} else {
			out.Ch = r
		}
	default:
		switch k {
		case tcell.KeyEnter:
			out.Key = term.KeyEnter
		case tcell.KeyTab, tcell.KeyBacktab:
			out.Key = term.KeyTab
		case tcell.KeyEsc:
			out.Key = term.KeyEsc
		case tcell.KeyBackspace:
			out.Key = term.KeyBackspace
		case tcell.KeyBackspace2:
			out.Key = term.KeyBackspace2
		case tcell.KeyDelete:
			out.Key = term.KeyDelete
		case tcell.KeyInsert:
			out.Key = term.KeyInsert
		case tcell.KeyUp:
			out.Key = term.KeyArrowUp
		case tcell.KeyDown:
			out.Key = term.KeyArrowDown
		case tcell.KeyLeft:
			out.Key = term.KeyArrowLeft
		case tcell.KeyRight:
			out.Key = term.KeyArrowRight
		case tcell.KeyPgUp:
			out.Key = term.KeyPgup
		case tcell.KeyPgDn:
			out.Key = term.KeyPgdn
		case tcell.KeyHome:
			out.Key = term.KeyHome
		case tcell.KeyEnd:
			out.Key = term.KeyEnd
		default:
			if k >= tcell.KeyF1 && k <= tcell.KeyF12 {
				out.Key = term.KeyF1 - term.Key(k-tcell.KeyF1)
			}
		}
	}
	if ctrl && !ctrlInKey {
		out.Mod |= term.ModCtrl
	}
	return out
}

// TCellToKeyString maps a tcell key event to the gomacs key binding string.
func TCellToKeyString(ev *tcell.EventKey) string {
	return ParseTermboxEvent(TCellToTermEvent(ev))
}

// IsTuiNavigationKey reports keys used by the host TUI for focus, tab, and
// cursor/history navigation (with Tab also handled explicitly by default).
func IsTuiNavigationKey(k tcell.Key) bool {
	switch k {
	case tcell.KeyTab, tcell.KeyBacktab, tcell.KeyUp, tcell.KeyDown, tcell.KeyLeft, tcell.KeyRight,
		tcell.KeyHome, tcell.KeyEnd, tcell.KeyPgUp, tcell.KeyPgDn:
		return true
	default:
		return false
	}
}

// DefaultKeyPassthrough leaves Tab, Backtab, and Esc to the host TUI and lets
// Alt/Meta navigation keys (for example Alt+Left/Alt+Right history navigation)
// pass through. Alt/Meta combined with an ordinary rune (like M-x) is not
// passed through so Emacs Meta chords still work inside the editor.
func DefaultKeyPassthrough(ev *tcell.EventKey) bool {
	if ev == nil {
		return false
	}
	if ev.Key() == tcell.KeyTab || ev.Key() == tcell.KeyBacktab || ev.Key() == tcell.KeyEsc {
		return true
	}
	if ev.Modifiers()&(tcell.ModAlt|tcell.ModMeta) != 0 && IsTuiNavigationKey(ev.Key()) {
		return true
	}
	return false
}

// KeyInputHandler adapts InputMachine to a tview InputCapture callback.
type KeyInputHandler struct {
	machine          *InputMachine
	extraPassthrough func(*tcell.EventKey) bool
	afterKey         func()
}

func NewKeyInputHandler(machine *InputMachine) *KeyInputHandler {
	if machine == nil {
		machine = DefaultInputMachine()
	}
	return &KeyInputHandler{machine: machine}
}

func (h *KeyInputHandler) Machine() *InputMachine {
	return h.machine
}

// SetExtraPassthrough installs an optional host predicate for additional
// TUI keys (for example global hotkeys) that must not reach the editor.
func (h *KeyInputHandler) SetExtraPassthrough(fn func(*tcell.EventKey) bool) {
	h.extraPassthrough = fn
}

// SetAfterKeyHook sets an optional callback invoked after each editor key is
// processed. It runs synchronously on the event loop goroutine, so adapters
// scheduling tview redraws must not block on QueueUpdateDraw here.
func (h *KeyInputHandler) SetAfterKeyHook(fn func()) {
	h.afterKey = fn
}

func (h *KeyInputHandler) Passthrough(ev *tcell.EventKey) bool {
	if DefaultKeyPassthrough(ev) {
		return true
	}
	if h.extraPassthrough != nil && h.extraPassthrough(ev) {
		return true
	}
	return false
}

// InputCapture implements the tview InputCapture signature. Passthrough keys
// are returned unchanged to tview; editor keys are fed one at a time to the
// machine and consumed by returning nil. It never blocks on future input.
func (h *KeyInputHandler) InputCapture(ev *tcell.EventKey) *tcell.EventKey {
	if ev == nil {
		return nil
	}
	if h.Passthrough(ev) {
		return ev
	}
	h.machine.HandleEvent(TCellToTermEvent(ev))
	if h.afterKey != nil {
		h.afterKey()
	}
	return nil
}

// AttachToBox installs InputCapture on a tview Box.
func (h *KeyInputHandler) AttachToBox(box *tview.Box) *tview.Box {
	if box != nil {
		box.SetInputCapture(h.InputCapture)
	}
	return box
}
