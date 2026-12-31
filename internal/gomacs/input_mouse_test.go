package gomacs

import (
	"testing"

	"github.com/alexript/tasking/internal/gomacs/term"
)

func TestMouseCommandsAndBindingsRemovedInFirstStage(t *testing.T) {
	InitEditor()
	env := NewLispInterp(false)
	defer env.Close()

	if len(Global.messages) != 0 {
		t.Fatalf("default config errors after mouse removal: %v", Global.messages)
	}
	for _, cmd := range []string{
		"mouse-set-point",
		"mouse-drag-region",
		"mwheel-scroll-up",
		"mwheel-scroll-down",
		"mouse-release",
		"mouse-yank-primary",
	} {
		if _, ok := funcnames[cmd]; ok {
			t.Fatalf("mouse command %q still registered", cmd)
		}
	}
	for _, key := range []string{"mouse1", "mouse2", "mouse4", "mouse5", "up-mouse"} {
		if Emacs.Children != nil {
			if _, bound := Emacs.Children[key]; bound {
				t.Fatalf("default mouse binding %q still present", key)
			}
		}
	}
}

func TestInputMachineNormalModeLeavesMouseEventsToHost(t *testing.T) {
	m := NewInputMachine()
	var keys []string
	m.SetNormalKeyHandler(func(k string) { keys = append(keys, k) })

	if m.HandleEvent(term.Event{Type: term.EventMouse, Key: term.MouseLeft, MouseX: 4, MouseY: 3}) {
		t.Fatal("normal-mode mouse event consumed instead of left to host")
	}
	if len(keys) != 0 {
		t.Fatalf("mouse event dispatched to normal key handler: %v", keys)
	}
	if !m.HandleEvent(term.Event{Type: term.EventKey, Ch: 'a'}) || len(keys) != 1 {
		t.Fatalf("key event after mouse was not delivered: keys=%v", keys)
	}

	got := ""
	m.StartMinibuffer("Prompt", "", nil, nil, func(s string) { got = s })
	m.HandleEvent(term.Event{Type: term.EventMouse, Key: term.MouseLeft, MouseX: 2, MouseY: 2})
	if m.MinibufferState().Buffer != "" {
		t.Fatal("mouse event modified minibuffer during prompt")
	}
	m.HandleEvent(term.Event{Type: term.EventKey, Ch: 'x'})
	m.HandleEvent(term.Event{Type: term.EventKey, Key: term.KeyEnter})
	if got != "x" {
		t.Fatalf("minibuffer result after mouse/key events = %q, want %q", got, "x")
	}
}
