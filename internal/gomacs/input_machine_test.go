package gomacs

import (
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/alexript/tasking/internal/gomacs/term"
)

func TestMinibufferPromptPureKeySteps(t *testing.T) {
	p := NewMinibufferPrompt("Find", "abc", nil, nil)
	if p.HandleKey("RIGHT") {
		t.Fatal("arrow key must not finish prompt")
	}
	p.HandleKey("LEFT")
	p.HandleKey("X")
	if p.Buffer != "abXc" || p.CursorPos != 3 {
		t.Fatalf("after LEFT+X buffer=%q pos=%d", p.Buffer, p.CursorPos)
	}
	p.HandleKey("Home")
	p.HandleKey("deletechar")
	if p.Buffer != "bXc" {
		t.Fatalf("after Home+deletechar buffer=%q", p.Buffer)
	}
	p.HandleKey("C-u")
	if p.Buffer != "" {
		t.Fatalf("C-u did not clear buffer: %q", p.Buffer)
	}
	p.HandleKey("RET")
	if !p.Done || p.Cancelled || p.Result != "" {
		t.Fatalf("RET result: %+v", p)
	}

	cancel := NewMinibufferPrompt("Replace", "def", nil, nil)
	cancel.HandleKey("z")
	if !cancel.HandleKey("C-g") || !cancel.Done || !cancel.Cancelled || cancel.Result != "def" {
		t.Fatalf("C-g cancel state: %+v", cancel)
	}

	called := 0
	cb := NewMinibufferPrompt("Prompt", "", nil, func(text, _ string) string {
		called++
		return text + "!"
	})
	cb.HandleKey("a")
	cb.HandleKey("RET")
	if called < 2 || cb.Result != "a!!" {
		t.Fatalf("callback results: called=%d result=%q", called, cb.Result)
	}
}

func TestInputMachineAsyncNonBlockingAndContinuations(t *testing.T) {
	screen := term.NewMemoryScreen(40, 8)
	prev := CurrentScreen()
	SetScreen(screen)
	t.Cleanup(func() { SetScreen(prev) })

	m := NewInputMachine()
	defer m.Close()

	miniResult := ""
	start := time.Now()
	m.StartMinibuffer("M-x", "", nil, nil, func(res string) {
		miniResult = res
		// Reentrant prompt from completion callback must not deadlock on locks.
		m.StartYesNo("Run it?", false, nil)
	})
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("StartMinibuffer took %v, expected non-blocking", elapsed)
	}
	if m.State() != InputStateMinibuffer || !m.PromptActive() {
		t.Fatalf("machine state = %v, want minibuffer", m.State())
	}

	start = time.Now()
	for _, r := range "cmd" {
		if !m.HandleEvent(term.Event{Type: term.EventKey, Ch: r}) {
			t.Fatal("HandleEvent did not consume key event in minibuffer")
		}
	}
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("3 HandleEvent calls took %v", elapsed)
	}
	if got := m.MinibufferState().Buffer; got != "cmd" {
		t.Fatalf("prompt state buffer = %q, want cmd", got)
	}
	m.HandleEvent(term.Event{Type: term.EventMouse, MouseX: 2, MouseY: 2})
	if m.MinibufferState().Buffer != "cmd" {
		t.Fatal("mouse event modified minibuffer")
	}

	m.HandleEvent(term.Event{Type: term.EventKey, Key: term.KeyEnter})
	if miniResult != "cmd" {
		t.Fatalf("minibuffer onDone result = %q, want cmd", miniResult)
	}
	if m.State() != InputStateYesNo {
		t.Fatalf("continuation did not transition to YesNo, state = %v", m.State())
	}

	yesResult := false
	m.StartYesNo("Sure?", true, func(v bool, _ error) { yesResult = v })
	m.HandleKey("x")
	if !m.PromptActive() {
		t.Fatal("irrelevant key dismissed yes/no prompt")
	}
	m.HandleKey("y")
	if yesResult != true || m.State() != InputStateNormal {
		t.Fatalf("yes result = %v, state = %v", yesResult, m.State())
	}

	cancelErr := error(nil)
	m.StartYesNo("Cancel?", true, func(_ bool, err error) { cancelErr = err })
	m.HandleKey("C-g")
	if cancelErr == nil {
		t.Fatal("C-g on cancellable yes/no did not return error")
	}

	m.StartYesNo("NoCancel?", false, func(_ bool, err error) { cancelErr = err })
	m.HandleKey("C-g")
	if !m.PromptActive() {
		t.Fatal("C-g on non-cancellable prompt should not close it")
	}
	m.HandleKey("n")
	if m.PromptActive() {
		t.Fatal("n did not close non-cancellable prompt")
	}
}

func TestInputMachineChoiceKeyAndMessagesStates(t *testing.T) {
	screen := term.NewMemoryScreen(50, 10)
	prev := CurrentScreen()
	SetScreen(screen)
	t.Cleanup(func() { SetScreen(prev) })

	m := NewInputMachine()
	defer m.Close()

	chosen := -1
	m.StartChoice("Buffer", []string{"one", "two", "three"}, 0, func(i int) { chosen = i })
	m.HandleKey("DOWN")
	m.HandleKey("DOWN")
	m.HandleKey("RET")
	if chosen != 2 {
		t.Fatalf("choice result = %d, want 2", chosen)
	}

	m.StartChoice("Buffer", []string{"a", "b"}, 1, func(i int) { chosen = i })
	m.HandleKey("C-g")
	if chosen != 1 {
		t.Fatalf("cancelled choice should return default 1, got %d", chosen)
	}

	gotKey := ""
	m.StartKeyPrompt("Replace?", []string{"y", "n"}, false, func(k string) { gotKey = k })
	m.HandleKey("x")
	if m.State() != InputStateKey || gotKey != "" {
		t.Fatal("disallowed key dismissed key prompt")
	}
	m.HandleKey("y")
	if gotKey != "y" || m.State() != InputStateNormal {
		t.Fatalf("key prompt result = %q, state = %v", gotKey, m.State())
	}

	rawResult := ""
	m.StartKeyPrompt("", nil, true, func(k string) { rawResult = k })
	m.HandleEvent(term.Event{Type: term.EventKey, Ch: 'R'})
	if rawResult != "R" {
		t.Fatalf("raw key result = %q, want R", rawResult)
	}

	m.StartMessages("line 1\nline 2")
	if m.State() != InputStateMessages {
		t.Fatalf("state after StartMessages = %v", m.State())
	}
	m.HandleKey("j")
	if m.State() != InputStateMessages {
		t.Fatal("scroll key closed pager")
	}
	m.HandleKey("q")
	if m.State() != InputStateNormal {
		t.Fatal("q did not close pager")
	}
}

func waitForState(t *testing.T, m *InputMachine, want InputMachineState) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for m.State() != want && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := m.State(); got != want {
		t.Fatalf("timed out waiting for machine state %v, got %v", want, got)
	}
}

func waitClosed(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("worker command did not finish after prompt completion")
	}
}

func TestInputMachineSyncBridgeOnWorkerDoesNotBlockEventLoop(t *testing.T) {
	screen := term.NewMemoryScreen(40, 8)
	prev := CurrentScreen()
	SetScreen(screen)
	t.Cleanup(func() { SetScreen(prev) })

	m := NewInputMachine()
	defer m.Close()

	var minVal string
	var yesVal bool
	start := time.Now()
	done := m.RunAsync(func() {
		minVal = m.PromptMinibufferSync("", "M-x", nil, nil)
		yesVal, _ = m.PromptYesNoSync("Sure?", true)
	})
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("RunAsync submission blocked caller for %v", elapsed)
	}
	waitForState(t, m, InputStateMinibuffer)
	select {
	case <-done:
		t.Fatal("worker finished before prompts were answered")
	default:
	}

	start = time.Now()
	m.HandleEvent(term.Event{Type: term.EventKey, Ch: 'h'})
	m.HandleEvent(term.Event{Type: term.EventKey, Ch: 'i'})
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("event loop thread blocked for %v while worker waited on prompt", elapsed)
	}
	select {
	case <-done:
		t.Fatal("worker finished before RET")
	default:
	}
	if screen.CellAt(0, 7).Ch != 'M' {
		t.Fatalf("prompt not rendered on widget bottom row: %+v", screen.CellAt(0, 7))
	}

	m.HandleEvent(term.Event{Type: term.EventKey, Key: term.KeyEnter})
	waitForState(t, m, InputStateYesNo)
	m.HandleKey("y")
	waitClosed(t, done)
	if minVal != "hi" || !yesVal {
		t.Fatalf("worker results = %q / %v, want hi / true", minVal, yesVal)
	}

	// Normal state routes keys to handler via SetNormalKeyHandler.
	gotNormal := ""
	m.SetNormalKeyHandler(func(k string) { gotNormal = k })
	m.HandleEvent(term.Event{Type: term.EventKey, Ch: 'z'})
	if gotNormal != "z" {
		t.Fatalf("normal handler got %q, want z", gotNormal)
	}

	// Close stops worker cleanly; RunAsync after Close completes immediately.
	m.Close()
	postClose := m.RunAsync(func() {})
	waitClosed(t, postClose)
}

func TestLegacyPromptHelpersThroughDefaultMachine(t *testing.T) {
	InitEditor()
	screen := term.NewMemoryScreen(80, 24)
	prevScreen := CurrentScreen()
	SetScreen(screen)
	defer SetScreen(prevScreen)

	prevMachine := DefaultInputMachine()
	m := NewInputMachine()
	SetDefaultInputMachine(m)
	defer func() {
		m.Close()
		SetDefaultInputMachine(prevMachine)
	}()

	var promptRes, keyRes, pressRes string
	var choiceRes int
	var yesRes bool
	done := m.RunAsync(func() {
		promptRes = editorPrompt("Search", nil)
		keyRes = editorGetKey()
		yesRes, _ = editorYesNoPrompt("Confirm?", false)
		choiceRes = editorChoiceIndex("Pick", []string{"a", "b"}, 0)
		pressRes = editorPressKey("Replace?", "y", "n")
	})

	waitForState(t, m, InputStateMinibuffer)
	m.HandleKey("q")
	m.HandleKey("RET")
	waitForState(t, m, InputStateKey)
	m.HandleEvent(term.Event{Type: term.EventKey, Key: term.KeyEnter})
	waitForState(t, m, InputStateYesNo)
	m.HandleKey("y")
	waitForState(t, m, InputStateChoice)
	m.HandleKey("DOWN")
	m.HandleKey("RET")
	// key prompt for editorPressKey
	waitForState(t, m, InputStateKey)
	m.HandleKey("n")
	waitClosed(t, done)

	if promptRes != "q" || keyRes != "RET" || !yesRes || choiceRes != 1 || pressRes != "n" {
		t.Fatalf("legacy results = %q %q %v %d %q", promptRes, keyRes, yesRes, choiceRes, pressRes)
	}
}

func TestMCTabCompletionCyclesWithoutNestedKeyReads(t *testing.T) {
	InitEditor()
	screen := term.NewMemoryScreen(80, 24)
	prevScreen := CurrentScreen()
	SetScreen(screen)
	defer SetScreen(prevScreen)

	prevMachine := DefaultInputMachine()
	m := NewInputMachine()
	SetDefaultInputMachine(m)
	defer func() {
		m.Close()
		SetDefaultInputMachine(prevMachine)
	}()

	var result string
	done := m.RunAsync(func() {
		result = tabCompletedEditorPrompt("M-x", func(prefix string) []string {
			switch prefix {
			case "al", "alpha", "alpine":
				return []string{"alpha", "alpine"}
			default:
				return []string{"alpha", "alpine"}
			}
		})
	})

	waitForState(t, m, InputStateMinibuffer)
	m.HandleKey("a")
	m.HandleKey("l")
	if got := m.MinibufferState().Buffer; got != "al" {
		t.Fatalf("typed query = %q, want al", got)
	}
	m.HandleEvent(term.Event{Type: term.EventKey, Key: term.KeyTab})
	if got := m.MinibufferState().Buffer; got != "alpha" {
		t.Fatalf("after first TAB buffer = %q, want alpha", got)
	}
	m.HandleEvent(term.Event{Type: term.EventKey, Key: term.KeyTab})
	if got := m.MinibufferState().Buffer; got != "alpine" {
		t.Fatalf("after second TAB buffer = %q, want alpine", got)
	}
	m.HandleKey("RET")
	waitClosed(t, done)
	if result != "alpine" {
		t.Fatalf("M-x tab completed result = %q, want alpine", result)
	}
}

func TestInputMachinePromptRendersInsideTCellRegion(t *testing.T) {
	sim := tcell.NewSimulationScreen("UTF-8")
	if err := sim.Init(); err != nil {
		t.Fatal(err)
	}
	defer sim.Fini()
	sim.SetSize(50, 20)
	sim.Clear()
	sim.Show()

	widget := NewTCellScreen(sim, 7, 4, 30, 10)
	prev := CurrentScreen()
	SetScreen(widget)
	t.Cleanup(func() { SetScreen(prev) })

	m := NewInputMachine()
	defer m.Close()
	m.StartMinibuffer("Find", "abc", nil, nil, nil)

	// Prompt bottom row in logical widget is y=9 -> physical y = 4 + 9 = 13, x = 7.
	if ch, _, _, _ := sim.GetContent(7, 13); ch != 'F' {
		t.Fatalf("expected prompt 'F' at (7,13), got %q", ch)
	}
	if ch, _, _, _ := sim.GetContent(6, 13); ch != ' ' && ch != 0 {
		t.Fatalf("cell left of widget region overwritten: %q", ch)
	}
	if ch, _, _, _ := sim.GetContent(7, 14); ch != ' ' && ch != 0 {
		t.Fatalf("cell below widget region overwritten: %q", ch)
	}

	m.HandleKey("RET")
	if ch, _, _, _ := sim.GetContent(7, 13); ch != ' ' && ch != 0 {
		t.Fatalf("prompt line not cleared after completion: %q", ch)
	}
}
