package tui

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"

	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const uxSynchronizationRune rune = '\ue000'

const uxSynchronizationModifiers = tcell.ModShift | tcell.ModCtrl | tcell.ModAlt | tcell.ModMeta | tcell.ModHyper

func isUXSynchronizationRune(value rune) bool {
	return value > uxSynchronizationRune && value < uxSynchronizationRune+0x1900
}

var ErrUXSessionActive = errors.New("a UX session is already active")

var uxSessionState = struct {
	sync.Mutex
	active bool
}{}

type UXDriverOptions struct {
	App    UXAppOptions
	Width  int
	Height int
	// Locale pins the interface locale for the lifetime of the driver,
	// overriding the locale configured on the loaded configuration.
	Locale string
}

type UXDriver struct {
	App    *App
	Screen tcell.SimulationScreen

	actionMu    sync.Mutex
	closeMu     sync.Mutex
	closed      bool
	closeErr    error
	closeDone   chan struct{}
	watcherDone chan struct{}
	runDone     chan struct{}
	errors      chan error
	runErr      error
	cancel      context.CancelFunc

	previousStyles tview.Theme
	draws          *uxEventSignal
	startupDone    chan struct{}
	startupOnce    sync.Once
	syncMu         sync.Mutex
	syncSequence   uint16
	pendingSync    *uxSyncRequest
}

type uxSyncRequest struct {
	id        rune
	callback  func()
	done      chan struct{}
	executed  bool
	cancelled bool
}

func StartUXDriver(ctx context.Context, fixture ux.Fixture, options UXDriverOptions) (*UXDriver, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := acquireUXSession(); err != nil {
		return nil, err
	}
	width, height := uxScreenSize(options.Width, options.Height)
	if width <= 0 || height <= 0 {
		releaseUXSession()
		return nil, fmt.Errorf("UX screen dimensions must be positive")
	}
	previousStyles := tview.Styles
	app, err := NewUXApp(ctx, fixture, UXAppOptions{
		Themes: options.App.Themes, Session: options.App.Session,
		TempParent: options.App.TempParent, Locale: options.Locale,
	})
	if err != nil {
		abortUXDriverStart(nil, previousStyles)
		return nil, err
	}
	baseScreen := tcell.NewSimulationScreen("UTF-8")
	if err := baseScreen.Init(); err != nil {
		abortUXDriverStart(app, previousStyles)
		return nil, fmt.Errorf("initialize UX simulation screen: %w", err)
	}
	lifetimeContext, cancel := context.WithCancel(ctx)
	driver := newUXDriver(app, baseScreen, previousStyles, cancel)
	driver.installEventHooks()
	driver.mountScreen(width, height)
	initialDraw := driver.draws.Value()
	go driver.runApp()
	if err := driver.awaitFirstDraw(ctx, initialDraw); err != nil {
		return nil, err
	}
	go driver.watchLifetime(lifetimeContext)
	return driver, nil
}

// uxScreenSize fills zero width or height with the default simulation size.
func uxScreenSize(width, height int) (int, int) {
	if width == 0 {
		width = 120
	}
	if height == 0 {
		height = 40
	}
	return width, height
}

// abortUXDriverStart unwinds a partially started driver: it closes the app
// when one was created, restores the terminal styles, and releases the
// session slot.
func abortUXDriverStart(app *App, previousStyles tview.Theme) {
	if app != nil {
		_ = app.CloseUX()
	}
	tview.Styles = previousStyles
	releaseUXSession()
}

func newUXDriver(app *App, screen tcell.SimulationScreen, previousStyles tview.Theme, cancel context.CancelFunc) *UXDriver {
	return &UXDriver{
		App: app, Screen: screen, closeDone: make(chan struct{}), watcherDone: make(chan struct{}), runDone: make(chan struct{}), errors: make(chan error, 1),
		cancel: cancel, previousStyles: previousStyles, draws: newUXEventSignal(), startupDone: make(chan struct{}),
	}
}

// installEventHooks wires the app event callbacks that drive the sync
// protocol and the draw signal, and normalizes double clicks to single
// clicks.
func (d *UXDriver) installEventHooks() {
	previousDraw := d.App.Application.GetAfterDrawFunc()
	d.App.Application.SetAfterDrawFunc(func(screen tcell.Screen) {
		if previousDraw != nil {
			previousDraw(screen)
		}
		d.finishSyncAfterDraw()
		d.draws.Signal()
		d.startupOnce.Do(func() { close(d.startupDone) })
	})
	previousKeys := d.App.Application.GetInputCapture()
	d.App.Application.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyRune && isUXSynchronizationRune(event.Rune()) && event.Modifiers() == uxSynchronizationModifiers {
			d.runSyncInEventLoop(event.Rune())
			return nil
		}
		if previousKeys != nil {
			return previousKeys(event)
		}
		return event
	})
	previousMouse := d.App.Application.GetMouseCapture()
	d.App.Application.SetMouseCapture(func(event *tcell.EventMouse, action tview.MouseAction) (*tcell.EventMouse, tview.MouseAction) {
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
		return event, action
	})
}

// mountScreen attaches the simulation screen to the app and sizes it.
func (d *UXDriver) mountScreen(width, height int) {
	d.App.Application.EnableMouse(true)
	d.App.Application.SetScreen(d.Screen)
	d.Screen.SetSize(width, height)
}

// runApp runs the app event loop and initiates the driver close when the
// loop stops.
func (d *UXDriver) runApp() {
	d.runErr = d.App.Run()
	if d.runErr != nil {
		d.errors <- d.runErr
	}
	close(d.errors)
	close(d.runDone)
	d.initiateClose()
}

// awaitFirstDraw blocks until the app rendered its first frame, the context
// ended, or the app stopped; on failure it closes the driver.
func (d *UXDriver) awaitFirstDraw(ctx context.Context, initialDraw uint64) error {
	if err := d.draws.WaitNextWithDone(ctx, initialDraw, d.runDone); err != nil {
		_ = d.Close(context.Background())
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return d.stoppedError()
	}
	if err := ctx.Err(); err != nil {
		_ = d.Close(context.Background())
		return err
	}
	d.Screen.Show()
	select {
	case <-d.runDone:
		_ = d.Close(context.Background())
		return d.stoppedError()
	default:
		return nil
	}
}

// watchLifetime closes the driver when the parent context ends, unless the
// driver was closed already.
func (d *UXDriver) watchLifetime(ctx context.Context) {
	defer close(d.watcherDone)
	select {
	case <-ctx.Done():
		_ = d.Close(context.Background())
	case <-d.closeDone:
	}
}

func acquireUXSession() error {
	uxSessionState.Lock()
	defer uxSessionState.Unlock()
	if uxSessionState.active {
		return ErrUXSessionActive
	}
	uxSessionState.active = true
	return nil
}

func releaseUXSession() {
	uxSessionState.Lock()
	uxSessionState.active = false
	uxSessionState.Unlock()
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
	case action.StorageWrite != nil:
		return d.writeStorage(ctx, *action.StorageWrite)
	case action.Restart != nil:
		return d.restart(ctx)
	default:
		return fmt.Errorf("unsupported UX action")
	}
}

func (d *UXDriver) writeStorage(ctx context.Context, action ux.StorageWriteAction) error {
	action = d.rebindStorageWrite(action)
	target := filepath.Join(d.App.Service.Root(), filepath.FromSlash(action.Path))
	if _, err := storage.WriteFileAtomic(target, []byte(action.Content), nil); err != nil {
		return fmt.Errorf("write UX storage fixture: %w", err)
	}
	var reloadErr error
	if err := d.syncWith(ctx, func() {
		reloadErr = d.App.Service.Reload()
		if reloadErr == nil {
			d.App.Refresh()
		}
	}); err != nil {
		return err
	}
	if reloadErr != nil {
		return fmt.Errorf("reload UX storage fixture: %w", reloadErr)
	}
	return nil
}

func (d *UXDriver) restart(ctx context.Context) error {
	var restartErr error
	if err := d.syncWith(ctx, func() { restartErr = d.App.restartUXSession() }); err != nil {
		return err
	}
	return restartErr
}

func (d *UXDriver) Close(ctx context.Context) error {
	d.initiateClose()
	select {
	case <-d.closeDone:
		return d.closeErr
	default:
	}
	select {
	case <-d.closeDone:
		return d.closeErr
	case <-ctx.Done():
		select {
		case <-d.closeDone:
			return d.closeErr
		default:
			return ctx.Err()
		}
	}
}

func (d *UXDriver) initiateClose() {
	d.closeMu.Lock()
	if d.closed {
		d.closeMu.Unlock()
		return
	}
	d.closed = true
	d.cancel()
	d.closeMu.Unlock()
	go d.closeResources()
}

func (d *UXDriver) closeResources() {
	select {
	case <-d.startupDone:
		select {
		case <-d.runDone:
		default:
			d.App.Application.Stop()
		}
	case <-d.runDone:
	}
	<-d.runDone
	d.actionMu.Lock()
	defer d.actionMu.Unlock()
	d.closeErr = d.runErr
	if err := d.App.CloseUX(); d.closeErr == nil && err != nil {
		d.closeErr = err
	}
	tview.Styles = d.previousStyles
	releaseUXSession()
	close(d.closeDone)
}

func (d *UXDriver) stoppedError() error {
	if d.runErr != nil {
		return fmt.Errorf("UX application stopped: %w", d.runErr)
	}
	return fmt.Errorf("UX application stopped")
}

func (d *UXDriver) syncWith(ctx context.Context, callback func()) error {
	select {
	case <-d.runDone:
		return d.stoppedError()
	default:
	}
	d.syncMu.Lock()
	if d.pendingSync != nil {
		d.syncMu.Unlock()
		return fmt.Errorf("UX synchronization is already pending")
	}
	d.syncSequence++
	if d.syncSequence == 0 || d.syncSequence >= 0x1900 {
		d.syncSequence = 1
	}
	request := &uxSyncRequest{
		id: uxSynchronizationRune + rune(d.syncSequence), callback: callback, done: make(chan struct{}),
	}
	d.pendingSync = request
	d.syncMu.Unlock()
	d.Screen.InjectKey(tcell.KeyRune, request.id, uxSynchronizationModifiers)
	select {
	case <-request.done:
		d.Screen.Show()
		return nil
	case <-d.runDone:
		return d.stoppedError()
	case <-ctx.Done():
		d.syncMu.Lock()
		request.cancelled = true
		if d.pendingSync == request {
			d.pendingSync = nil
		}
		d.syncMu.Unlock()
		return ctx.Err()
	}
}

func (d *UXDriver) runSyncInEventLoop(id rune) {
	d.syncMu.Lock()
	request := d.pendingSync
	if request != nil && request.id != id {
		request = nil
	}
	var callback func()
	if request != nil {
		request.executed = true
		if !request.cancelled {
			callback = request.callback
		}
	}
	d.syncMu.Unlock()
	if callback != nil {
		callback()
	}
}

func (d *UXDriver) finishSyncAfterDraw() {
	d.syncMu.Lock()
	request := d.pendingSync
	if request != nil && request.executed {
		d.pendingSync = nil
		close(request.done)
	}
	d.syncMu.Unlock()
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
	return s.WaitNextWithDone(ctx, previous, nil)
}

func (s *uxEventSignal) WaitNextWithDone(ctx context.Context, previous uint64, done <-chan struct{}) error {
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
		case <-done:
			return fmt.Errorf("event source stopped")
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
