package gomacs

import (
	"errors"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/gomacs/term"
	termutil "github.com/alexript/tasking/internal/gomacs/termutil"
)

// InputMachineState identifies the active input/prompt mode of InputMachine.
type InputMachineState int

const (
	InputStateNormal InputMachineState = iota
	InputStateMinibuffer
	InputStateYesNo
	InputStateChoice
	InputStateKey
	InputStateMessages
)

// MinibufferPrompt is the minibuffer (e.g. M-x) editing state. It advances one
// key per HandleKey call and never polls an input source itself.
type MinibufferPrompt struct {
	Prompt    string
	Buffer    string
	DefVal    string
	CursorPos int
	Cursor    int
	Offset    int
	Done      bool
	Cancelled bool
	Result    string

	refresh  func(int, int)
	callback func(string, string) string
}

func NewMinibufferPrompt(prompt, defval string, refresh func(int, int), callback func(string, string) string) *MinibufferPrompt {
	p := &MinibufferPrompt{
		Prompt: prompt, DefVal: defval, refresh: refresh, callback: callback,
	}
	if defval != "" {
		x, _ := CurrentScreen().Size()
		p.Buffer = defval
		p.CursorPos = len(defval)
		if termutil.RunewidthStr(defval) > x && x > 0 {
			p.Cursor = x - 1
			p.Offset = len(defval) + 1 - x
		} else {
			p.Cursor = termutil.RunewidthStr(defval)
		}
	}
	return p
}

func (p *MinibufferPrompt) applyCallback(key string) {
	if p.callback == nil {
		return
	}
	if result := p.callback(p.Buffer, key); result != p.Buffer {
		p.Offset = 0
		p.Buffer, _, p.CursorPos, p.Cursor = recalcBuffer(result)
	}
}

// HandleKey applies one key string to the prompt. Returns true when the prompt
// is complete (p.Result holds the final string, p.Cancelled marks C-c/C-g).
func (p *MinibufferPrompt) HandleKey(key string) bool {
	buflen := len(p.Buffer)
	x, _ := CurrentScreen().Size()
	backspace := func() {
		if buflen == 0 || p.CursorPos <= 0 {
			return
		}
		if p.CursorPos == buflen {
			r, rs := utf8.DecodeLastRuneInString(p.Buffer)
			p.Buffer = p.Buffer[:buflen-rs]
			p.CursorPos -= rs
			p.Cursor -= termutil.Runewidth(r)
		} else {
			r, rs := utf8.DecodeLastRuneInString(p.Buffer[:p.CursorPos])
			p.Buffer = p.Buffer[:p.CursorPos-rs] + p.Buffer[p.CursorPos:]
			p.CursorPos -= rs
			p.Cursor -= termutil.Runewidth(r)
		}
	}
	switch key {
	case "LEFT", "C-b":
		if p.CursorPos > 0 {
			r, rs := utf8.DecodeLastRuneInString(p.Buffer[:p.CursorPos])
			p.CursorPos -= rs
			p.Cursor -= termutil.Runewidth(r)
		}
	case "RIGHT", "C-f":
		if p.CursorPos < buflen {
			r, rs := utf8.DecodeRuneInString(p.Buffer[p.CursorPos:])
			p.CursorPos += rs
			p.Cursor += termutil.Runewidth(r)
		}
	case "C-a", "Home":
		p.CursorPos, p.Cursor, p.Offset = 0, 0, 0
	case "C-e", "End":
		p.CursorPos = buflen
		if termutil.RunewidthStr(p.Buffer) > x && x > 0 {
			p.Cursor = x - 1
			p.Offset = buflen + 1 - x
		} else {
			p.Cursor = termutil.RunewidthStr(p.Buffer)
		}
	case "C-y":
		bp := p.CursorPos
		p.Buffer, _, p.CursorPos, p.Cursor = recalcBuffer(p.Buffer[:p.CursorPos] + Global.Clipboard + p.Buffer[p.CursorPos:])
		p.CursorPos = bp + len(Global.Clipboard)
		p.Cursor = termutil.RunewidthStr(p.Buffer[:p.CursorPos])
	case "C-c", "C-g":
		p.applyCallback(key)
		p.Done, p.Cancelled, p.Result = true, true, p.DefVal
		return true
	case "RET":
		p.applyCallback(key)
		p.Done, p.Result = true, p.Buffer
		return true
	case "C-d", "deletechar":
		if p.CursorPos < buflen {
			r, rs := utf8.DecodeRuneInString(p.Buffer[p.CursorPos:])
			p.CursorPos += rs
			p.Cursor += termutil.Runewidth(r)
			backspace()
		} else {
			p.applyCallback(key)
			return false
		}
	case "DEL", "C-h":
		backspace()
	case "C-u":
		p.Buffer, buflen, p.CursorPos, p.Cursor, p.Offset = "", 0, 0, 0, 0
	case "M-DEL":
		if buflen > 0 && p.CursorPos > 0 {
			delto := backwordWordIndex(p.Buffer, p.CursorPos)
			p.Buffer = p.Buffer[:delto] + p.Buffer[p.CursorPos:]
			p.CursorPos = delto
			p.Cursor = termutil.RunewidthStr(p.Buffer[:p.CursorPos])
		}
	case "M-d":
		if buflen > 0 && p.CursorPos < buflen {
			delto := forwardWordIndex(p.Buffer, p.CursorPos)
			p.Buffer = p.Buffer[:p.CursorPos] + p.Buffer[delto:]
		}
	case "M-b":
		if buflen > 0 && p.CursorPos > 0 {
			p.CursorPos = backwordWordIndex(p.Buffer, p.CursorPos)
			p.Cursor = termutil.RunewidthStr(p.Buffer[:p.CursorPos])
		}
	case "M-f":
		if buflen > 0 && p.CursorPos < buflen {
			p.CursorPos = forwardWordIndex(p.Buffer, p.CursorPos)
			p.Cursor = termutil.RunewidthStr(p.Buffer[:p.CursorPos])
		}
	case "C-i", "TAB":
		p.Buffer = p.Buffer[:p.CursorPos] + "\t" + p.Buffer[p.CursorPos:]
		p.CursorPos++
		p.Cursor++
	default:
		if utf8.RuneCountInString(key) == 1 {
			p.Buffer = p.Buffer[:p.CursorPos] + key + p.Buffer[p.CursorPos:]
			p.CursorPos += len(key)
			p.Cursor += termutil.Runewidth([]rune(key)[0])
		}
	}
	p.applyCallback(key)
	return false
}

// Render draws the prompt on the bottom line of the given widget screen.
func (p *MinibufferPrompt) Render(screen Screen) {
	if screen == nil {
		return
	}
	x, y := screen.Size()
	if y <= 0 || x <= 0 {
		return
	}
	iw := termutil.RunewidthStr(p.Prompt + ": ")
	if p.refresh != nil {
		p.refresh(x, y)
	}
	for iw+p.Cursor >= x && p.Cursor > 0 {
		p.Offset++
		p.Cursor--
	}
	for iw+p.Cursor < iw && p.Cursor > 0 && x > iw {
		p.Offset--
		p.Cursor++
	}
	t, _ := trimWidgetString(p.Buffer, p.Offset)
	printLineTo(screen, p.Prompt+": "+t, 0, y-1)
	clearLineTail(screen, y-1, iw+termutil.RunewidthStr(t))
	screen.SetCursor(clampInt(iw+p.Cursor, 0, x-1), y-1)
	screen.Flush()
}

// YesNoPrompt holds a y/n confirmation prompt's state.
type YesNoPrompt struct {
	Prompt      string
	AllowCancel bool
	Done        bool
	Value       bool
	Err         error
}

func NewYesNoPrompt(prompt string, allowCancel bool) *YesNoPrompt {
	return &YesNoPrompt{Prompt: prompt, AllowCancel: allowCancel}
}

func (p *YesNoPrompt) HandleKey(key string) bool {
	switch key {
	case "y", "Y":
		p.Value, p.Done = true, true
		return true
	case "n", "N":
		p.Value, p.Done = false, true
		return true
	case "C-g", "C-c", "ESC":
		if p.AllowCancel {
			p.Value, p.Done, p.Err = false, true, errors.New("user cancelled")
			return true
		}
	}
	return false
}

func (p *YesNoPrompt) Render(screen Screen) {
	renderPromptLine(screen, p.Prompt+" (y/n)")
}

// ChoicePrompt holds a list-choice prompt's state.
type ChoicePrompt struct {
	Title     string
	Choices   []string
	Def       int
	Selection int
	Offset    int
	ColOffset int
	Done      bool
	Result    int
}

func NewChoicePrompt(title string, choices []string, def int) *ChoicePrompt {
	selection := def
	nc := len(choices) - 1
	if selection < 0 || selection > nc {
		selection = 0
	}
	return &ChoicePrompt{Title: title, Choices: choices, Def: def, Selection: selection}
}

func (p *ChoicePrompt) HandleKey(key string) bool {
	if len(p.Choices) == 0 {
		if key == "RET" || key == "C-c" || key == "C-g" {
			p.Result, p.Done = p.Def, true
			return true
		}
		return false
	}
	nc := len(p.Choices) - 1
	switch key {
	case "C-v", "next":
		p.Selection += 5
		if p.Selection > nc {
			p.Selection = nc
		}
	case "M-v", "prior":
		p.Selection -= 5
		if p.Selection < 0 {
			p.Selection = 0
		}
	case "C-c", "C-g":
		p.Result, p.Done = p.Def, true
		return true
	case "UP", "C-p":
		if p.Selection > 0 {
			p.Selection--
		}
	case "DOWN", "C-n":
		if p.Selection < nc {
			p.Selection++
		}
	case "LEFT", "C-b":
		if p.ColOffset > 0 {
			p.ColOffset--
		}
	case "RIGHT", "C-f":
		p.ColOffset++
	case "C-a", "Home":
		p.ColOffset = 0
	case "M-<":
		p.Selection = 0
	case "M->":
		p.Selection = nc
	case "RET":
		p.Result, p.Done = p.Selection, true
		return true
	}
	return false
}

func (p *ChoicePrompt) Render(screen Screen) {
	if screen == nil {
		return
	}
	_, sy := screen.Size()
	screen.Clear(term.ColorDefault, term.ColorDefault)
	printLineTo(screen, p.Title, 0, 0)
	for i := 0; i < len(p.Choices) && i+1 < sy-1; i++ {
		row := p.Offset + i
		if row < 0 || row >= len(p.Choices) {
			continue
		}
		prefix := "  "
		if row == p.Selection {
			prefix = "> "
		}
		ts, _ := trimWidgetString(p.Choices[row], p.ColOffset)
		printLineTo(screen, prefix+ts, 1, i+1)
	}
	screen.Flush()
}

// KeyPrompt waits for a single key (optionally restricted to a set of allowed
// key strings, or a raw character capture for quoted-insert/zap).
type KeyPrompt struct {
	Prompt  string
	Keys    []string
	Raw     bool
	KeyOnly bool
	Done    bool
	Result  string
}

func (p *KeyPrompt) HandleKey(key string) bool {
	if len(p.Keys) > 0 {
		allowed := false
		for _, candidate := range p.Keys {
			if key == candidate {
				allowed = true
				break
			}
		}
		if !allowed {
			return false
		}
	}
	p.Result, p.Done = key, true
	return true
}

func (p *KeyPrompt) Render(screen Screen) {
	if p.Prompt == "" {
		return
	}
	label := p.Prompt
	if len(p.Keys) > 0 {
		label += " ("
		for i, k := range p.Keys {
			if i > 0 {
				label += "/"
			}
			label += k
		}
		label += ")"
	}
	renderPromptLine(screen, label)
}

// MessagePager holds the scrollable messages viewer state.
type MessagePager struct {
	Lines   []string
	OffsetY int
	OffsetX int
	Done    bool
}

func NewMessagePager(messages ...string) *MessagePager {
	lines := make([]string, 0, len(messages)*2)
	for _, msg := range messages {
		for _, line := range strings.Split(msg, "\n") {
			lines = append(lines, line)
		}
	}
	return &MessagePager{Lines: lines}
}

func (p *MessagePager) HandleKey(key string) bool {
	switch key {
	case "q", "C-c", "C-g", "RET":
		p.Done = true
		return true
	case "DOWN", "j", "C-n":
		p.OffsetY++
	case "UP", "k", "C-p":
		if p.OffsetY > 0 {
			p.OffsetY--
		}
	case "LEFT", "h", "C-b":
		if p.OffsetX > 0 {
			p.OffsetX--
		}
	case "RIGHT", "l", "C-f":
		p.OffsetX++
	case "next", "C-v":
		p.OffsetY += 5
	case "prior", "M-v":
		p.OffsetY -= 5
		if p.OffsetY < 0 {
			p.OffsetY = 0
		}
	case "Home", "C-a":
		p.OffsetX = 0
	case "g", "M-<":
		p.OffsetY = 0
	case "G", "M->":
		p.OffsetY = len(p.Lines) - 1
		if p.OffsetY < 0 {
			p.OffsetY = 0
		}
	}
	return false
}

func (p *MessagePager) Render(screen Screen) {
	if screen == nil {
		return
	}
	_, sy := screen.Size()
	screen.Clear(term.ColorDefault, term.ColorDefault)
	visibleRows := sy - 1
	if visibleRows < 1 {
		visibleRows = 1
	}
	maxOffset := len(p.Lines) - visibleRows
	if maxOffset < 0 {
		maxOffset = 0
	}
	if p.OffsetY > maxOffset {
		p.OffsetY = maxOffset
	}
	for i := 0; i < visibleRows && sy > 0; i++ {
		idx := p.OffsetY + i
		if idx >= len(p.Lines) || i >= sy-1 {
			break
		}
		ts, _ := trimWidgetString(p.Lines[idx], p.OffsetX)
		printLineTo(screen, ts, 0, i)
	}
	if sy > 0 {
		footer := strings.Repeat(" ", maxInt(0, screenWidth(screen)))
		printStringFg(screen, footer, 0, sy-1, term.AttrReverse)
		printStringFg(screen, "^C, ^G, q to quit.", 0, sy-1, term.AttrReverse)
	}
	screen.Flush()
}

func screenWidth(screen Screen) int {
	w, _ := screen.Size()
	return w
}

type promptSession struct {
	kind    InputMachineState
	mini    *MinibufferPrompt
	yesno   *YesNoPrompt
	choice  *ChoicePrompt
	key     *KeyPrompt
	pager   *MessagePager
	rawChar bool
	noMouse bool
	result  any
	doneCh  chan struct{}
	onDone  func(any)
}

func (s *promptSession) handleKey(key string) bool {
	switch s.kind {
	case InputStateMinibuffer:
		return s.mini.HandleKey(key)
	case InputStateYesNo:
		return s.yesno.HandleKey(key)
	case InputStateChoice:
		return s.choice.HandleKey(key)
	case InputStateKey:
		return s.key.HandleKey(key)
	case InputStateMessages:
		return s.pager.HandleKey(key)
	}
	return false
}

func (s *promptSession) handleEventKey(ev term.Event) (string, bool) {
	if s.kind == InputStateKey {
		if ev.Type != term.EventKey {
			return "", false
		}
		if s.key.Raw || s.rawChar {
			if ev.Ch != 0 {
				return string(ev.Ch), true
			}
			return ParseTermboxEvent(ev), true
		}
		if s.noMouse {
			return "", true
		}
		return ParseTermboxEvent(ev), true
	}
	if ev.Type != term.EventKey {
		return "", false
	}
	return ParseTermboxEvent(ev), true
}

func (s *promptSession) value() any {
	switch s.kind {
	case InputStateMinibuffer:
		return s.mini.Result
	case InputStateYesNo:
		return yesNoOutcome{value: s.yesno.Value, err: s.yesno.Err}
	case InputStateChoice:
		return s.choice.Result
	case InputStateKey:
		return s.key.Result
	default:
		return nil
	}
}

func (s *promptSession) render(screen Screen) {
	switch s.kind {
	case InputStateMinibuffer:
		s.mini.Render(screen)
	case InputStateYesNo:
		s.yesno.Render(screen)
	case InputStateChoice:
		s.choice.Render(screen)
	case InputStateKey:
		s.key.Render(screen)
	case InputStateMessages:
		s.pager.Render(screen)
	}
}

type yesNoOutcome struct {
	value bool
	err   error
}

// InputMachine consumes input events one at a time without blocking an input
// goroutine or polling an event source. Active prompts live in state and render
// into CurrentScreen() (the widget region). Prompt callbacks run outside the
// machine mutex so completions may start subsequent prompts safely.
type InputMachine struct {
	mu       sync.Mutex
	state    InputMachineState
	session  *promptSession
	onKey    func(string)
	onResize func()
	onRender func()

	workerMu sync.Mutex
	cmdQueue chan func()
	quitCh   chan struct{}
	workerOn bool
	closed   bool
}

func NewInputMachine() *InputMachine {
	return &InputMachine{state: InputStateNormal, quitCh: make(chan struct{})}
}

func (m *InputMachine) State() InputMachineState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

func (m *InputMachine) PromptActive() bool {
	return m.State() != InputStateNormal
}

func (m *InputMachine) MinibufferState() *MinibufferPrompt {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session != nil {
		return m.session.mini
	}
	return nil
}

func (m *InputMachine) SetNormalKeyHandler(fn func(string)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onKey = fn
}

func (m *InputMachine) SetResizeHandler(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onResize = fn
}

func (m *InputMachine) SetRenderHook(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onRender = fn
}

// HandleEvent consumes a single input event (key or resize) and never blocks
// on further input. Normal-mode mouse events are not editor commands and are
// left unhandled (returns false) for the host widget to process.
func (m *InputMachine) HandleEvent(ev term.Event) bool {
	m.mu.Lock()
	sess := m.session
	resizeFn := m.onResize
	m.mu.Unlock()
	if ev.Type == term.EventResize {
		m.Render()
		if resizeFn != nil {
			resizeFn()
		}
		return true
	}
	if sess != nil {
		key, ok := sess.handleEventKey(ev)
		if !ok {
			return false
		}
		if key == "" {
			return true
		}
		m.handleSessionKey(sess, key)
		return true
	}
	if ev.Type == term.EventMouse {
		return false
	}
	if ev.Type == term.EventKey {
		m.HandleKey(ParseTermboxEvent(ev))
		return true
	}
	return false
}

// HandleKey feeds one key string into the state machine without blocking on
// any subsequent input. Returns true when the machine was in a prompt or a
// normal-key handler consumed the key.
func (m *InputMachine) HandleKey(key string) bool {
	m.mu.Lock()
	sess := m.session
	onKey := m.onKey
	m.mu.Unlock()
	if sess == nil {
		if onKey != nil {
			onKey(key)
			return true
		}
		return false
	}
	m.handleSessionKey(sess, key)
	return true
}

func (m *InputMachine) handleSessionKey(sess *promptSession, key string) {
	if sess.handleKey(key) {
		m.finishSession(sess)
		return
	}
	sess.render(CurrentScreen())
}

func (m *InputMachine) finishSession(sess *promptSession) {
	res := sess.value()
	sess.result = res
	ch := sess.doneCh
	onDone := sess.onDone
	m.mu.Lock()
	if m.session != sess {
		m.mu.Unlock()
		return
	}
	m.session = nil
	m.state = InputStateNormal
	m.mu.Unlock()

	clearIdlePromptLine(CurrentScreen())
	if onDone != nil {
		onDone(res)
	}
	if ch != nil {
		// Last interaction with this session: wakes any sync worker.
		ch <- struct{}{}
	}
}

// CancelPrompt cancels the active prompt (if any), restoring normal input
// state and unblocking any worker goroutine waiting on the prompt bridge.
func (m *InputMachine) CancelPrompt() {
	m.mu.Lock()
	sess := m.session
	m.mu.Unlock()
	if sess == nil {
		return
	}
	switch sess.kind {
	case InputStateMinibuffer:
		sess.mini.Done, sess.mini.Cancelled, sess.mini.Result = true, true, sess.mini.DefVal
	case InputStateYesNo:
		sess.yesno.Done, sess.yesno.Value, sess.yesno.Err = true, false, errors.New("user cancelled")
	case InputStateChoice:
		sess.choice.Result, sess.choice.Done = sess.choice.Def, true
	case InputStateKey:
		sess.key.Result, sess.key.Done = "", true
	case InputStateMessages:
		sess.pager.Done = true
	}
	m.finishSession(sess)
}

// Render draws the currently active prompt into the widget screen.
func (m *InputMachine) Render() {
	m.mu.Lock()
	sess := m.session
	onRender := m.onRender
	m.mu.Unlock()
	screen := CurrentScreen()
	if sess != nil {
		sess.render(screen)
	} else if onRender == nil {
		clearIdlePromptLine(screen)
	}
	if onRender != nil {
		onRender()
	}
}

func (m *InputMachine) newSession(s *promptSession) *promptSession {
	s.doneCh = make(chan struct{}, 1)
	// Render privately before publishing so no other goroutine can race with
	// this initial draw. After publication the caller never touches s fields
	// until woken by doneCh (or for async callers, never at all).
	s.render(CurrentScreen())
	m.mu.Lock()
	m.session = s
	m.state = s.kind
	m.mu.Unlock()
	return s
}

func clearIdlePromptLine(screen Screen) {
	if screen == nil {
		return
	}
	w, h := screen.Size()
	if h <= 0 {
		return
	}
	for x := 0; x < w; x++ {
		screen.SetCell(x, h-1, ' ', term.ColorDefault, term.ColorDefault)
	}
	screen.Flush()
}

func (m *InputMachine) StartMinibuffer(prompt, defval string, refresh func(int, int), callback func(string, string) string, onDone func(string)) {
	p := NewMinibufferPrompt(prompt, defval, refresh, callback)
	s := &promptSession{kind: InputStateMinibuffer, mini: p}
	if onDone != nil {
		s.onDone = func(v any) { onDone(v.(string)) }
	}
	m.newSession(s)
}

func (m *InputMachine) StartYesNo(prompt string, allowCancel bool, onDone func(bool, error)) {
	p := NewYesNoPrompt(prompt, allowCancel)
	s := &promptSession{kind: InputStateYesNo, yesno: p}
	if onDone != nil {
		s.onDone = func(v any) { o := v.(yesNoOutcome); onDone(o.value, o.err) }
	}
	m.newSession(s)
}

func (m *InputMachine) StartChoice(title string, choices []string, def int, onDone func(int)) {
	p := NewChoicePrompt(title, choices, def)
	s := &promptSession{kind: InputStateChoice, choice: p}
	if onDone != nil {
		s.onDone = func(v any) { onDone(v.(int)) }
	}
	m.newSession(s)
}

func (m *InputMachine) StartKeyPrompt(prompt string, keys []string, raw bool, onDone func(string)) {
	s := &promptSession{kind: InputStateKey, key: &KeyPrompt{Prompt: prompt, Keys: keys, Raw: raw}}
	if onDone != nil {
		s.onDone = func(v any) { onDone(v.(string)) }
	}
	m.newSession(s)
}

func (m *InputMachine) StartMessages(messages ...string) {
	m.newSession(&promptSession{kind: InputStateMessages, pager: NewMessagePager(messages...)})
}

// PromptMinibufferSync runs a minibuffer prompt for callers on an editor
// command worker goroutine. Only the caller goroutine waits; the event loop
// continues calling HandleEvent/HandleKey without blocking.
func (m *InputMachine) PromptMinibufferSync(defval, prompt string, refresh func(int, int), callback func(string, string) string) string {
	sess := m.newSession(&promptSession{kind: InputStateMinibuffer, mini: NewMinibufferPrompt(prompt, defval, refresh, callback)})
	<-sess.doneCh
	return sess.result.(string)
}

func (m *InputMachine) PromptYesNoSync(prompt string, allowCancel bool) (bool, error) {
	sess := m.newSession(&promptSession{kind: InputStateYesNo, yesno: NewYesNoPrompt(prompt, allowCancel)})
	<-sess.doneCh
	out := sess.result.(yesNoOutcome)
	return out.value, out.err
}

func (m *InputMachine) PromptChoiceSync(title string, choices []string, def int) int {
	sess := m.newSession(&promptSession{kind: InputStateChoice, choice: NewChoicePrompt(title, choices, def)})
	<-sess.doneCh
	return sess.result.(int)
}

func (m *InputMachine) PromptKeySync(prompt string, keys []string, raw, noMouse bool) string {
	sess := m.newSession(&promptSession{
		kind: InputStateKey, key: &KeyPrompt{Prompt: prompt, Keys: keys, Raw: raw},
		rawChar: raw, noMouse: noMouse,
	})
	<-sess.doneCh
	return sess.result.(string)
}

func (m *InputMachine) ShowMessagesSync(messages ...string) {
	sess := m.newSession(&promptSession{kind: InputStateMessages, pager: NewMessagePager(messages...)})
	<-sess.doneCh
}

// RunAsync executes fn on the machine's single serial command worker
// goroutine and returns a channel closed when fn completes. Synchronous prompt
// bridges inside fn therefore never run on the tview event loop goroutine.
func (m *InputMachine) RunAsync(fn func()) <-chan struct{} {
	done := make(chan struct{})
	m.workerMu.Lock()
	if m.closed {
		m.workerMu.Unlock()
		close(done)
		return done
	}
	if !m.workerOn {
		m.workerOn = true
		m.cmdQueue = make(chan func(), 128)
		go m.workerLoop(m.cmdQueue, m.quitCh)
	}
	queue := m.cmdQueue
	m.workerMu.Unlock()
	wrapped := func() {
		defer close(done)
		fn()
	}
	select {
	case queue <- wrapped:
	case <-m.quitCh:
		close(done)
	}
	return done
}

func (m *InputMachine) workerLoop(queue <-chan func(), quit <-chan struct{}) {
	for {
		select {
		case fn := <-queue:
			fn()
		case <-quit:
			return
		}
	}
}

// Close stops the command worker without blocking callers.
func (m *InputMachine) Close() {
	m.workerMu.Lock()
	defer m.workerMu.Unlock()
	if m.closed {
		return
	}
	m.closed = true
	if m.workerOn {
		close(m.quitCh)
	}
}

var (
	defaultMachineMu sync.Mutex
	defaultMachine   = NewInputMachine()
)

// DefaultInputMachine returns the process-wide input machine used by the
// legacy editor prompt helpers.
func DefaultInputMachine() *InputMachine {
	defaultMachineMu.Lock()
	defer defaultMachineMu.Unlock()
	if defaultMachine == nil {
		defaultMachine = NewInputMachine()
	}
	return defaultMachine
}

// SetDefaultInputMachine replaces the process-wide input machine (passing nil
// creates a fresh machine).
func SetDefaultInputMachine(m *InputMachine) {
	defaultMachineMu.Lock()
	defer defaultMachineMu.Unlock()
	if m == nil {
		m = NewInputMachine()
	}
	defaultMachine = m
}

func recalcBuffer(result string) (string, int, int, int) {
	rlen := len(result)
	return result, rlen, rlen, termutil.RunewidthStr(result)
}

func backwordWordIndex(buffer string, bufpos int) int {
	r, rs := utf8.DecodeLastRuneInString(buffer[:bufpos])
	ret := bufpos - rs
	r, rs = utf8.DecodeLastRuneInString(buffer[:ret])
	for ret > 0 && termutil.WordCharacter(r) {
		ret -= rs
		r, rs = utf8.DecodeLastRuneInString(buffer[:ret])
	}
	return ret
}

func forwardWordIndex(buffer string, bufpos int) int {
	r, rs := utf8.DecodeRuneInString(buffer[bufpos:])
	ret := bufpos + rs
	r, rs = utf8.DecodeRuneInString(buffer[ret:])
	for ret < len(buffer) && termutil.WordCharacter(r) {
		ret += rs
		r, rs = utf8.DecodeRuneInString(buffer[ret:])
	}
	return ret
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func renderPromptLine(screen Screen, text string) {
	if screen == nil {
		return
	}
	_, y := screen.Size()
	if y <= 0 {
		return
	}
	printLineTo(screen, text, 0, y-1)
	clearLineTail(screen, y-1, termutil.RunewidthStr(text))
	screen.Flush()
}

func printLineTo(screen Screen, s string, x, y int) {
	for ix := 0; ix < screenWidth(screen); ix++ {
		screen.SetCell(ix, y, ' ', term.ColorDefault, term.ColorDefault)
	}
	printStringFg(screen, s, x, y, term.ColorDefault)
}

func clearLineTail(screen Screen, y, startX int) {
	w := screenWidth(screen)
	for ix := startX; ix < w; ix++ {
		if ix >= 0 {
			screen.SetCell(ix, y, ' ', term.ColorDefault, term.ColorDefault)
		}
	}
}

func printStringFg(screen Screen, s string, x, y int, fg term.Attribute) {
	col := x
	for _, ru := range s {
		w := termutil.Runewidth(ru)
		if w <= 0 {
			w = 1
		}
		screen.SetCell(col, y, ru, fg, term.ColorDefault)
		col += w
	}
}

func trimWidgetString(s string, coloff int) (string, int) {
	if coloff <= 0 {
		return s, 0
	}
	col := 0
	for idx, ru := range s {
		if col >= coloff {
			return s[idx:], col - coloff
		}
		w := termutil.Runewidth(ru)
		if w <= 0 {
			w = 1
		}
		col += w
	}
	return "", coloff
}
