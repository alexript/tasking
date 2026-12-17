package tui

import (
	"context"
	"fmt"
	"sync"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const uxSynchronizationRune rune = 0

const uxSynchronizationModifiers = tcell.ModShift | tcell.ModCtrl | tcell.ModAlt | tcell.ModMeta | tcell.ModHyper

type UXDriverOptions struct {
	App    UXAppOptions
	Width  int
	Height int
}

type UXDriver struct {
	App    *App
	Screen tcell.SimulationScreen

	actionMu  sync.Mutex
	closeMu   sync.Mutex
	closed    bool
	closeErr  error
	closeDone chan struct{}
	runDone   chan struct{}
	errors    chan error
	runErr    error
	draws     *uxEventSignal
	keys      *uxEventSignal
	mice      *uxEventSignal
}

func StartUXDriver(ctx context.Context, fixture ux.Fixture, options UXDriverOptions) (*UXDriver, error) {
	width, height := options.Width, options.Height
	if width == 0 {
		width = 120
	}
	if height == 0 {
		height = 40
	}
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("UX screen dimensions must be positive")
	}
	app, err := NewUXApp(ctx, fixture, options.App)
	if err != nil {
		return nil, err
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		_ = app.CloseUX()
		return nil, fmt.Errorf("initialize UX simulation screen: %w", err)
	}
	driver := &UXDriver{
		App: app, Screen: screen, closeDone: make(chan struct{}), runDone: make(chan struct{}), errors: make(chan error, 1),
		draws: newUXEventSignal(), keys: newUXEventSignal(), mice: newUXEventSignal(),
	}
	previousDraw := app.Application.GetAfterDrawFunc()
	app.Application.SetAfterDrawFunc(func(screen tcell.Screen) {
		if previousDraw != nil {
			previousDraw(screen)
		}
		driver.draws.Signal()
	})
	previousKeys := app.Application.GetInputCapture()
	app.Application.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyRune && event.Rune() == uxSynchronizationRune && event.Modifiers() == uxSynchronizationModifiers {
			driver.keys.Signal()
			return nil
		}
		result := event
		if previousKeys != nil {
			result = previousKeys(event)
		}
		driver.keys.Signal()
		return result
	})
	previousMouse := app.Application.GetMouseCapture()
	app.Application.SetMouseCapture(func(event *tcell.EventMouse, action tview.MouseAction) (*tcell.EventMouse, tview.MouseAction) {
		if previousMouse != nil {
			event, action = previousMouse(event, action)
		}
		switch action {
		case tview.MouseLeftDoubleClick:
			action = tview.MouseLeftClick
		case tview.MouseMiddleDoubleClick:
			action = tview.MouseMiddleClick
		case tview.MouseRightDoubleClick:
			action = tview.MouseRightClick
		}
		driver.mice.Signal()
		return event, action
	})
	app.Application.EnableMouse(true)
	app.Application.SetScreen(screen)
	screen.SetSize(width, height)
	go func() {
		driver.runErr = app.Run()
		if driver.runErr != nil {
			driver.errors <- driver.runErr
		}
		close(driver.errors)
		close(driver.runDone)
	}()
	initialDraw := driver.draws.Value()
	if err := driver.draws.WaitNext(ctx, initialDraw); err != nil {
		_ = driver.Close(context.Background())
		return nil, err
	}
	select {
	case <-driver.runDone:
		_ = app.CloseUX()
		return nil, fmt.Errorf("UX application stopped during startup: %w", driver.runErr)
	default:
	}
	return driver, nil
}

func (d *UXDriver) Errors() <-chan error {
	return d.errors
}

func (d *UXDriver) Perform(ctx context.Context, action ux.Action) error {
	if err := action.Validate(); err != nil {
		return err
	}
	d.actionMu.Lock()
	defer d.actionMu.Unlock()
	d.closeMu.Lock()
	closed := d.closed
	d.closeMu.Unlock()
	if closed {
		return fmt.Errorf("UX driver is closed")
	}
	switch {
	case action.Key != nil:
		return d.injectKey(ctx, *action.Key)
	case action.Text != nil:
		return d.injectText(ctx, action.Text.Text)
	case action.Click != nil:
		return d.injectClick(ctx, *action.Click)
	case action.Resize != nil:
		return d.resize(ctx, *action.Resize)
	default:
		return fmt.Errorf("unsupported UX action")
	}
}

func (d *UXDriver) Close(ctx context.Context) error {
	d.actionMu.Lock()
	d.closeMu.Lock()
	if d.closed {
		done := d.closeDone
		d.closeMu.Unlock()
		d.actionMu.Unlock()
		select {
		case <-done:
			return d.closeErr
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	d.closed = true
	d.closeMu.Unlock()
	d.App.Application.Stop()
	select {
	case <-d.runDone:
	case <-ctx.Done():
		d.actionMu.Unlock()
		return ctx.Err()
	}
	d.closeErr = d.runErr
	if err := d.App.CloseUX(); d.closeErr == nil && err != nil {
		d.closeErr = err
	}
	close(d.closeDone)
	d.actionMu.Unlock()
	return d.closeErr
}

func (d *UXDriver) barrier() error {
	select {
	case <-d.runDone:
		if d.runErr != nil {
			return d.runErr
		}
		return fmt.Errorf("UX application stopped")
	default:
	}
	d.App.Application.QueueUpdateDraw(func() {})
	return nil
}

type uxEventSignal struct {
	mu      sync.Mutex
	value   uint64
	changed chan struct{}
}

func newUXEventSignal() *uxEventSignal {
	return &uxEventSignal{changed: make(chan struct{})}
}

func (s *uxEventSignal) Signal() {
	s.mu.Lock()
	s.value++
	close(s.changed)
	s.changed = make(chan struct{})
	s.mu.Unlock()
}

func (s *uxEventSignal) Value() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.value
}

func (s *uxEventSignal) WaitNext(ctx context.Context, previous uint64) error {
	for {
		s.mu.Lock()
		if s.value > previous {
			s.mu.Unlock()
			return nil
		}
		changed := s.changed
		s.mu.Unlock()
		select {
		case <-changed:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
