package gomacs

import (
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/alexript/tasking/internal/gomacs/term"
)

func TestTCellToKeyStringAndEnumMapping(t *testing.T) {
	cases := []struct {
		name string
		ev   *tcell.EventKey
		key  term.Key
		want string
	}{
		{"rune a", tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone), 0, "a"},
		{"ctrl s rune form", tcell.NewEventKey(tcell.KeyRune, 's', tcell.ModCtrl), term.KeyCtrlS, "C-s"},
		{"ctrl enum without mod mask", tcell.NewEventKey(tcell.KeyCtrlX, 0, tcell.ModNone), term.KeyCtrlX, "C-x"},
		{"ctrl alt x", tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModCtrl|tcell.ModAlt), term.KeyCtrlX, "C-M-x"},
		{"meta alt x", tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModAlt), 0, "M-x"},
		{"mac meta mod x", tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModMeta), 0, "M-x"},
		{"meta alt enter", tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModAlt), term.KeyEnter, "M-RET"},
		{"ctrl enter", tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModCtrl), term.KeyEnter, "C-RET"},
		{"ctrl left", tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModCtrl), term.KeyArrowLeft, "C-LEFT"},
		{"ctrl alt left", tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModCtrl|tcell.ModAlt), term.KeyArrowLeft, "C-M-LEFT"},
		{"enter", tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), term.KeyEnter, "RET"},
		{"tab", tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone), term.KeyTab, "TAB"},
		{"esc", tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone), term.KeyEsc, "ESC"},
		{"f1", tcell.NewEventKey(tcell.KeyF1, 0, tcell.ModNone), term.KeyF1, "f1"},
		{"f12", tcell.NewEventKey(tcell.KeyF12, 0, tcell.ModNone), term.KeyF12, "f12"},
		{"f5 alt", tcell.NewEventKey(tcell.KeyF5, 0, tcell.ModAlt), term.KeyF5, "M-f5"},
		{"shift rune X", tcell.NewEventKey(tcell.KeyRune, 'X', tcell.ModShift), 0, "X"},
		{"ctrl space", tcell.NewEventKey(tcell.KeyCtrlSpace, 0, tcell.ModCtrl), term.KeyCtrlSpace, "C-@"},
	}
	for _, tc := range cases {
		got := TCellToKeyString(tc.ev)
		if got != tc.want {
			t.Errorf("%s: TCellToKeyString = %q, want %q", tc.name, got, tc.want)
		}
		te := TCellToTermEvent(tc.ev)
		if te.Type != term.EventKey || te.Key != tc.key {
			t.Errorf("%s: term.Key = %v (0x%x), want enum %v (0x%x)", tc.name, te.Key, te.Key, tc.key, tc.key)
		}
		if ks := ParseTermboxEvent(te); ks != tc.want {
			t.Errorf("%s: ParseTermboxEvent(TCellToTermEvent) = %q, want %q (consistency)", tc.name, ks, tc.want)
		}
	}
}

func TestDefaultKeyPassthroughPolicy(t *testing.T) {
	m := NewKeyInputHandler(NewInputMachine())
	defer m.Machine().Close()
	normalKeys := make(chan string, 16)
	m.Machine().SetNormalKeyHandler(func(k string) { normalKeys <- k })

	passthroughEvents := []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone),
		tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModShift), // normalized to KeyBacktab
		tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone),
		tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModAlt),
		tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModAlt),
		tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModMeta), // mac Meta+Right host nav
	}
	for _, ev := range passthroughEvents {
		got := m.InputCapture(ev)
		if got != ev {
			t.Errorf("event %v must be passed through unchanged", ev.Name())
		}
		select {
		case k := <-normalKeys:
			t.Fatalf("passthrough key reached editor normal handler: %q", k)
		default:
		}
	}

	// Alt+Tab / Shift+Tab also pass through via Tab/Backtab rules.
	if got := m.InputCapture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModAlt)); got == nil {
		t.Fatal("Alt+Tab must pass to TUI")
	}

	// Meta rune chords belong to editor (M-x), not TUI passthrough.
	for _, mod := range []tcell.ModMask{tcell.ModAlt, tcell.ModMeta} {
		if got := m.InputCapture(tcell.NewEventKey(tcell.KeyRune, 'x', mod)); got != nil {
			t.Fatal("M-x must be captured by editor")
		}
		select {
		case k := <-normalKeys:
			if k != "M-x" {
				t.Fatalf("normal handler got %q, want M-x", k)
			}
		case <-time.After(time.Second):
			t.Fatal("editor did not receive M-x")
		}
	}

	// Ordinary letter captured.
	if got := m.InputCapture(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone)); got != nil {
		t.Fatal("plain editor key must be consumed")
	}
	if k := <-normalKeys; k != "a" {
		t.Fatalf("got %q, want a", k)
	}

	// Extra passthrough predicate for host global hotkey Ctrl+C.
	if m.InputCapture(tcell.NewEventKey(tcell.KeyRune, 'c', tcell.ModCtrl)) != nil {
		t.Fatal("without extra predicate Ctrl+C goes to editor")
	}
	if k := <-normalKeys; k != "C-c" {
		t.Fatalf("expected C-c in normal handler, got %q", k)
	}
	m.SetExtraPassthrough(func(ev *tcell.EventKey) bool { return ev.Modifiers()&tcell.ModCtrl != 0 })
	if got := m.InputCapture(tcell.NewEventKey(tcell.KeyRune, 'c', tcell.ModCtrl)); got == nil {
		t.Fatal("Ctrl+C must pass through to TUI when configured")
	}
}

func TestInputCaptureInBoxWrapHandlerAndPromptPassthrough(t *testing.T) {
	m := NewInputMachine()
	defer m.Close()
	h := NewKeyInputHandler(m)
	box := h.AttachToBox(tview.NewBox())

	innerKeys := make(chan string, 8)
	inner := func(ev *tcell.EventKey, _ func(p tview.Primitive)) {
		innerKeys <- ev.Name()
	}
	wrapped := box.WrapInputHandler(inner)
	setFocus := func(p tview.Primitive) {}

	tabEv := tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)
	wrapped(tabEv, setFocus)
	select {
	case name := <-innerKeys:
		if name != "Tab" {
			t.Fatalf("inner handler got %q, want Tab", name)
		}
	default:
		t.Fatal("passthrough Tab did not reach TUI default handler")
	}

	// Plain 'a' is consumed by editor (normal handler absent -> ignored by editor),
	// so inner TUI handler must not receive it.
	wrapped(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone), setFocus)
	select {
	case name := <-innerKeys:
		t.Fatalf("inner TUI handler unexpectedly received %q", name)
	default:
	}

	// During prompt, Tab and Esc still pass through to TUI; letters feed prompt.
	m.StartMinibuffer("Find", "", nil, nil, nil)
	wrapped(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone), setFocus)
	wrapped(tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone), setFocus)
	if !m.PromptActive() || m.State() != InputStateMinibuffer {
		t.Fatal("Tab/Esc during prompt must not close minibuffer state")
	}
	// Drain two passthrough entries from inner handler.
	<-innerKeys
	<-innerKeys
	for _, r := range "ok" {
		wrapped(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone), setFocus)
	}
	wrapped(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), setFocus)
	if m.PromptActive() {
		t.Fatal("RET from InputCapture did not finish minibuffer")
	}
	if m.MinibufferState() != nil {
		t.Fatal("session pointer not cleared")
	}
}

func TestCancelPromptUnblocksWorkerBridge(t *testing.T) {
	screen := term.NewMemoryScreen(40, 8)
	prev := CurrentScreen()
	SetScreen(screen)
	defer SetScreen(prev)

	m := NewInputMachine()
	defer m.Close()
	var res string
	done := m.RunAsync(func() { res = m.PromptMinibufferSync("", "P", nil, nil) })
	waitForState(t, m, InputStateMinibuffer)
	m.CancelPrompt()
	waitClosed(t, done)
	if m.PromptActive() {
		t.Fatal("CancelPrompt left prompt active")
	}
	// CancelPrompt with no active prompt is a harmless no-op.
	m.CancelPrompt()
	_ = res
}

func TestKeyInputHandlerWithSimulationScreenWindowsMacModifiers(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(80, 24)

	m := NewInputMachine()
	defer m.Close()
	h := NewKeyInputHandler(m)

	// Windows-style Ctrl key enum and Ctrl+letter rune event.
	sim.InjectKey(tcell.KeyCtrlS, 0, tcell.ModCtrl)
	ev := sim.PollEvent().(*tcell.EventKey)
	if got := TCellToKeyString(ev); got != "C-s" {
		t.Fatalf("windows Ctrl+S mapped to %q, want C-s", got)
	}
	sim.InjectKey(tcell.KeyRune, 's', tcell.ModCtrl)
	ev = sim.PollEvent().(*tcell.EventKey)
	if got := TCellToKeyString(ev); got != "C-s" {
		t.Fatalf("windows Ctrl+rune s mapped to %q, want C-s", got)
	}
	sim.InjectKey(tcell.KeyTab, 0, tcell.ModShift)
	ev = sim.PollEvent().(*tcell.EventKey)
	if got := h.InputCapture(ev); got == nil || ev.Key() != tcell.KeyBacktab {
		t.Fatal("windows Shift+Tab (Backtab) must pass to TUI")
	}

	// macOS Option reported as ModAlt and as ModMeta: both map to Meta M-...
	for _, tc := range []struct {
		ch  rune
		mod tcell.ModMask
	}{
		{'x', tcell.ModAlt},
		{'p', tcell.ModMeta},
	} {
		sim.InjectKey(tcell.KeyRune, tc.ch, tc.mod)
		ev = sim.PollEvent().(*tcell.EventKey)
		want := "M-" + string(tc.ch)
		if got := TCellToKeyString(ev); got != want {
			t.Fatalf("mac meta %+v mapped to %q, want %q", tc, got, want)
		}
		if got := h.InputCapture(ev); got != nil {
			t.Fatal("M-rune chord must be captured by editor")
		}
	}
	// macOS Command/Meta+Ctrl letter preserves both.
	sim.InjectKey(tcell.KeyRune, 'z', tcell.ModCtrl|tcell.ModMeta)
	ev = sim.PollEvent().(*tcell.EventKey)
	if got := TCellToKeyString(ev); got != "C-M-z" {
		t.Fatalf("Ctrl+Meta+z mapped to %q, want C-M-z", got)
	}
	// mac Meta+Right host history navigation passes through.
	sim.InjectKey(tcell.KeyRight, 0, tcell.ModMeta)
	ev = sim.PollEvent().(*tcell.EventKey)
	if got := h.InputCapture(ev); got == nil {
		t.Fatal("Meta+Right navigation must pass to TUI")
	}
}

func TestTViewApplicationLoopOnSimulationScreenWithInputCapture(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	app := tview.NewApplication().SetScreen(sim)

	m := NewInputMachine()
	defer m.Close()
	normalKeys := make(chan string, 16)
	m.SetNormalKeyHandler(func(k string) { normalKeys <- k })
	h := NewKeyInputHandler(m)

	box := tview.NewBox()
	h.AttachToBox(box)
	app.SetRoot(box, true)
	appSeen := make(chan tcell.Key, 32)
	app.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		appSeen <- ev.Key()
		return ev
	})

	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer func() {
		app.Stop()
		select {
		case <-runDone:
		case <-time.After(3 * time.Second):
			t.Log("tview app Run did not return promptly on Stop")
		}
	}()

	ready := make(chan struct{})
	go func() { app.QueueUpdate(func() { close(ready) }) }()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Fatal("tview event loop did not become ready")
	}

	sim.InjectKey(tcell.KeyRune, 'a', tcell.ModNone)
	select {
	case k := <-normalKeys:
		if k != "a" {
			t.Fatalf("normal key = %q, want a", k)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("tview loop did not deliver editor key a")
	}
	select {
	case got := <-appSeen:
		if got != tcell.KeyRune {
			t.Fatalf("app observer first key = %v, want KeyRune for a", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("app observer did not see 'a' key")
	}

	sim.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	sim.InjectKey(tcell.KeyEsc, 0, tcell.ModNone)
	sim.InjectKey(tcell.KeyLeft, 0, tcell.ModAlt)
	// All three must still reach the application-level observer (TUI saw them),
	// and none may reach the editor normal handler.
	for _, wantKey := range []tcell.Key{tcell.KeyTab, tcell.KeyEsc, tcell.KeyLeft} {
		select {
		case got := <-appSeen:
			if got != wantKey {
				t.Fatalf("app observer got key %v, want %v", got, wantKey)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("app did not see navigation key %v", wantKey)
		}
		select {
		case k := <-normalKeys:
			t.Fatalf("navigation key leaked into editor normal handler: %q", k)
		case <-time.After(50 * time.Millisecond):
		}
	}

	// Open an async prompt and drive it through the live tview event loop.
	promptResult := make(chan string, 1)
	m.StartMinibuffer("Go", "", nil, nil, func(res string) { promptResult <- res })
	for _, ch := range []rune{'4', '2'} {
		sim.InjectKey(tcell.KeyRune, ch, tcell.ModNone)
	}
	sim.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	select {
	case res := <-promptResult:
		if res != "42" {
			t.Fatalf("prompt result via live tview loop = %q, want 42", res)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("prompt did not complete through live tview event loop")
	}
}
