package tui

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	acp "github.com/coder/acp-go-sdk"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type fakeAgentSession struct {
	updates   chan acp.SessionNotification
	cancelled chan struct{}
	once      sync.Once
}

func (s *fakeAgentSession) Prompt(ctx context.Context, text string) (acp.PromptResponse, error) {
	s.updates <- acp.SessionNotification{Update: acp.UpdateAgentMessageText(text)}
	if text == "wait" {
		select {
		case <-s.cancelled:
			return acp.PromptResponse{StopReason: acp.StopReasonCancelled}, nil
		case <-ctx.Done():
			return acp.PromptResponse{}, ctx.Err()
		}
	}
	return acp.PromptResponse{StopReason: acp.StopReasonEndTurn}, nil
}
func (s *fakeAgentSession) Cancel(context.Context) error {
	s.once.Do(func() { close(s.cancelled) })
	return nil
}

func TestAgentActionsFollowConfiguration(t *testing.T) {
	app, _ := newTestApp(t)
	actions := []struct {
		id   ActionID
		rune rune
	}{{ActionAgent, 'A'}, {ActionProjectAgent, 'P'}, {ActionPickWork, 'W'}}
	assertAvailable := func(wanted bool) {
		t.Helper()
		hints := app.Actions.Hints()
		for _, action := range actions {
			label := app.Actions.actions[action.id].Label
			if strings.Contains(hints, label) != wanted || app.Actions.Available(action.id) != wanted {
				t.Fatalf("action %s availability = %t, hints = %q, want %t", action.id, !wanted, hints, wanted)
			}
			if handled := app.Actions.Handle(tcell.NewEventKey(tcell.KeyRune, action.rune, tcell.ModNone)); handled != wanted {
				t.Fatalf("action %s handled = %t, want %t", action.id, handled, wanted)
			}
			if wanted {
				if app.agentSelection == nil {
					t.Fatalf("action %s did not open agent selection", action.id)
				}
				app.closeAgentSelection()
			}
		}
	}
	assertAvailable(false)
	if strings.Contains(app.Status.GetText(false), "no agents") {
		t.Fatalf("unavailable ACP key produced an error: %q", app.Status.GetText(false))
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		screen.SetSize(size.width, size.height)
		app.Layout().SetRect(0, 0, size.width, size.height)
		app.Layout().Draw(screen)
		if content := simulationText(screen, size.width, size.height); strings.Contains(content, "agent for") {
			t.Fatalf("screen without agents contains ACP hints:\n%s", content)
		}
	}

	settings := app.ShowSettings()
	settings.Agents.SetText("first:\n  command: agent-one\nsecond:\n  command: agent-two\n", true)
	if err := settings.ApplySession(); err != nil {
		t.Fatal(err)
	}
	settings.Close()
	assertAvailable(true)

	settings = app.ShowSettings()
	settings.Agents.SetText("{}", true)
	if err := settings.ApplySession(); err != nil {
		t.Fatal(err)
	}
	settings.Close()
	assertAvailable(false)
}

func TestAgentScreenStreamingCancelAndClose(t *testing.T) {
	app, _ := newTestApp(t)
	var ui sync.Mutex
	app.queueUpdate = func(update func()) { ui.Lock(); defer ui.Unlock(); update() }
	fake := &fakeAgentSession{updates: make(chan acp.SessionNotification, 10), cancelled: make(chan struct{})}
	screen := app.showAgentStart(func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
		return fake, fake.updates, func() error { return nil }, nil
	})
	<-screen.ready
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(100, 30)
	screen.Layout.SetRect(0, 0, 100, 30)
	screen.Layout.Draw(simulation)
	screen.Prompt.SetText("streamed")
	screen.Send()
	waitForAgentOutput(t, screen, "streamed")
	waitForAgentOutput(t, screen, "end_turn")
	screen.Prompt.SetText("wait")
	screen.Send()
	waitForAgentOutput(t, screen, "wait")
	if got := spinnerOperations(screen); got != 1 {
		t.Fatalf("operations during prompt = %d", got)
	}
	screen.Cancel()
	waitForAgentOutput(t, screen, "cancelled")
	waitForSpinnerOperations(t, screen, 0)
	screen.Close()
	if app.activeAgent != nil {
		t.Fatal("agent screen was not closed")
	}
}

func TestApplicationExitClosesAgent(t *testing.T) {
	app, _ := newTestApp(t)
	var ui sync.Mutex
	app.queueUpdate = func(update func()) { ui.Lock(); defer ui.Unlock(); update() }
	fake := &fakeAgentSession{updates: make(chan acp.SessionNotification, 10), cancelled: make(chan struct{})}
	closed := make(chan struct{})
	screen := app.showAgentStart(func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
		return fake, fake.updates, func() error {
			close(closed)
			return nil
		}, nil
	})
	<-screen.ready
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(100, 20)
	app.Application.SetScreen(simulation)
	done := make(chan error, 1)
	go func() { done <- app.Run() }()
	app.Application.QueueUpdateDraw(func() { app.Application.Stop() })
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("application did not stop")
	}
	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("agent close was not called during application exit")
	}
}

func TestParallelPermissionRequestsReceiveSeparateAnswers(t *testing.T) {
	app, _ := newTestApp(t)
	var ui sync.Mutex
	app.queueUpdate = func(update func()) { ui.Lock(); defer ui.Unlock(); update() }
	fake := &fakeAgentSession{updates: make(chan acp.SessionNotification, 10), cancelled: make(chan struct{})}
	screen := app.showAgentStart(func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
		return fake, fake.updates, func() error { return nil }, nil
	})
	<-screen.ready
	first := make(chan bool, 1)
	second := make(chan bool, 1)
	go func() {
		allowed, _ := app.authorizeAgent(context.Background(), acpclient.PermissionRequest{Operation: "first"})
		first <- allowed
	}()
	modal := waitPermissionModal(t, app)
	go func() {
		allowed, _ := app.authorizeAgent(context.Background(), acpclient.PermissionRequest{Operation: "second"})
		second <- allowed
	}()
	modal.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
	select {
	case allowed := <-first:
		if !allowed {
			t.Fatal("first request was denied")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first permission request remains blocked")
	}
	modal = waitPermissionModal(t, app)
	modal.InputHandler()(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), func(tview.Primitive) {})
	modal.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
	select {
	case allowed := <-second:
		if allowed {
			t.Fatal("second request was allowed")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("second permission request remains blocked")
	}
	screen.Close()
}

func TestAgentStartShowsSpinner(t *testing.T) {
	app, _ := newTestApp(t)
	var ui sync.Mutex
	app.queueUpdate = func(update func()) { ui.Lock(); defer ui.Unlock(); update() }
	fake := &fakeAgentSession{updates: make(chan acp.SessionNotification, 10), cancelled: make(chan struct{})}
	started := make(chan struct{})
	release := make(chan struct{})
	screen := app.showAgentStart(func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
		close(started)
		<-release
		return fake, fake.updates, func() error { return nil }, nil
	})
	<-started
	if got := spinnerOperations(screen); got != 1 {
		t.Fatalf("operations during start = %d", got)
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 10)
	app.Layout().SetRect(0, 0, 120, 10)
	app.Layout().Draw(simulation)
	if content := simulationText(simulation, 120, 10); !strings.Contains(content, "⠋") {
		t.Fatalf("spinner is not visible:\n%s", content)
	}
	close(release)
	<-screen.ready
	waitForSpinnerOperations(t, screen, 0)
	screen.Close()
}

func TestAgentStartFailsWithoutTaskingExecutable(t *testing.T) {
	app, task := newTestApp(t)
	expected := errors.New("executable unavailable")
	original := executablePath
	executablePath = func() (string, error) { return "", expected }
	t.Cleanup(func() { executablePath = original })
	start := app.startAgentSession(acpclient.AgentConfig{Command: "must-not-start"}, task.ID)
	_, _, _, err := start(context.Background())
	if !errors.Is(err, expected) {
		t.Fatalf("start error = %v", err)
	}
}

func TestAgentScreenReconnectsAfterDisconnect(t *testing.T) {
	app, _ := newTestApp(t)
	var ui sync.Mutex
	app.queueUpdate = func(update func()) { ui.Lock(); defer ui.Unlock(); update() }
	first := &fakeAgentSession{updates: make(chan acp.SessionNotification, 10), cancelled: make(chan struct{})}
	second := &fakeAgentSession{updates: make(chan acp.SessionNotification, 10), cancelled: make(chan struct{})}
	starts := 0
	firstClosed := make(chan struct{})
	var closeFirst sync.Once
	screen := app.showAgentStart(func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
		starts++
		fake := first
		closeAgent := func() error { return nil }
		if starts == 1 {
			closeAgent = func() error {
				closeFirst.Do(func() { close(firstClosed) })
				return nil
			}
		} else {
			fake = second
		}
		return fake, fake.updates, closeAgent, nil
	})
	<-screen.ready
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 20)
	screen.Layout.SetRect(0, 0, 120, 20)
	screen.Layout.Draw(simulation)
	if content := simulationText(simulation, 120, 20); !strings.Contains(content, "Ctrl-R reconnect") {
		t.Fatalf("agent footer = %q", content)
	}
	close(first.updates)
	waitForAgentOutput(t, screen, "Agent disconnected")
	screen.Layout.InputHandler()(tcell.NewEventKey(tcell.KeyCtrlR, 0, tcell.ModNone), func(tview.Primitive) {})
	select {
	case <-firstClosed:
	case <-time.After(2 * time.Second):
		t.Fatal("disconnected agent was not closed")
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		screen.mu.Lock()
		current := screen.session
		screen.mu.Unlock()
		if current == second {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("reconnected session = %#v", current)
		}
		time.Sleep(5 * time.Millisecond)
	}
	screen.Prompt.SetText("second connection")
	screen.Send()
	waitForAgentOutput(t, screen, "second connection")
	waitForAgentOutput(t, screen, "end_turn")
	screen.Close()
}

func TestAgentSelectionWithMultipleConfigurations(t *testing.T) {
	app, _ := newTestApp(t)
	var ui sync.Mutex
	app.queueUpdate = func(update func()) { ui.Lock(); defer ui.Unlock(); update() }
	app.Config.Values["agents"] = map[string]any{
		"alpha": map[string]any{"command": "fake-alpha"},
		"zeta":  map[string]any{"command": "fake-zeta"},
	}
	selectedName := ""
	fake := &fakeAgentSession{updates: make(chan acp.SessionNotification, 10), cancelled: make(chan struct{})}
	app.agentFactory = func(config acpclient.AgentConfig, _ domain.ID) agentStart {
		selectedName = config.Name
		return func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
			return fake, fake.updates, func() error { return nil }, nil
		}
	}
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'A', tcell.ModNone))
	if app.agentSelection == nil || app.activeAgent != nil {
		t.Fatal("multiple agents did not open the selection screen")
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(100, 20)
	app.agentSelection.SetRect(0, 0, 100, 20)
	app.agentSelection.Draw(simulation)
	if content := simulationText(simulation, 100, 20); !strings.Contains(content, "alpha") || !strings.Contains(content, "zeta") {
		t.Fatalf("agent selection = %q", content)
	}
	app.agentSelection.SetCurrentItem(1)
	app.agentSelection.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
	screen := app.activeAgent
	if screen == nil {
		t.Fatal("selected agent did not open")
	}
	<-screen.ready
	if selectedName != "zeta" || !strings.Contains(screen.Output.GetTitle(), "zeta") {
		t.Fatalf("selected agent = %q, title = %q", selectedName, screen.Output.GetTitle())
	}
	screen.Close()
}

func TestBlockedWorkShowsDependenciesAndFilters(t *testing.T) {
	app, task := newTestApp(t)
	blocker := domain.ID("BUG-01JEXAMPLE0000000000000")
	view := app.showBlockedWork(service.PickWorkResult{
		BlockedCandidates: []service.BlockedCandidate{{Entity: task, BlockingDependencies: []domain.ID{blocker}}},
		Reason:            service.WorkReason{AppliedFilters: service.PickWorkInput{Kinds: []domain.Kind{domain.KindTask}}},
	})
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 20)
	view.SetRect(0, 0, 120, 20)
	view.Draw(simulation)
	content := simulationText(simulation, 120, 20)
	for _, wanted := range []string{"No ready work candidates", string(task.ID), string(blocker), "kinds: [task]"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("blocked work view does not contain %q:\n%s", wanted, content)
		}
	}
	view.InputHandler()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), func(tview.Primitive) {})
	if name, _ := app.Pages.GetFrontPage(); name != "main" {
		t.Fatalf("page after Escape = %q", name)
	}
}

func TestProjectAndRecommendedAgentActions(t *testing.T) {
	t.Run("project", func(t *testing.T) {
		app, _, selected, _ := newFakeAgentAction(t)
		app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'P', tcell.ModNone))
		screen := app.activeAgent
		if screen == nil {
			t.Fatal("project agent did not open")
		}
		<-screen.ready
		if *selected != "" {
			t.Fatalf("project entity ID = %s", *selected)
		}
		screen.Close()
	})
	t.Run("recommended work", func(t *testing.T) {
		app, task, selected, _ := newFakeAgentAction(t)
		app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'W', tcell.ModNone))
		screen := app.activeAgent
		if screen == nil {
			t.Fatal("recommended agent did not open")
		}
		<-screen.ready
		if *selected != task.ID {
			t.Fatalf("recommended entity ID = %s, want %s", *selected, task.ID)
		}
		waitForAgentOutput(t, screen, "Recommended "+string(task.ID))
		waitForAgentOutput(t, screen, "no blocking dependencies")
		screen.Close()
	})
	t.Run("no ready candidates", func(t *testing.T) {
		app, task, _, _ := newFakeAgentAction(t)
		if err := app.Service.Complete(t.Context(), task.ID); err != nil {
			t.Fatal(err)
		}
		app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'W', tcell.ModNone))
		name, page := app.Pages.GetFrontPage()
		if app.activeAgent != nil || name != "blocked-work" || !strings.Contains(page.(*tview.TextView).GetText(true), "No blocked candidates") {
			t.Fatalf("page = %q, content = %q", name, page.(*tview.TextView).GetText(true))
		}
	})
}

func newFakeAgentAction(t *testing.T) (*App, *domain.Entity, *domain.ID, *fakeAgentSession) {
	t.Helper()
	app, task := newTestApp(t)
	var ui sync.Mutex
	app.queueUpdate = func(update func()) { ui.Lock(); defer ui.Unlock(); update() }
	app.Config.Values["agents"] = map[string]any{"test": map[string]any{"command": "fake"}}
	fake := &fakeAgentSession{updates: make(chan acp.SessionNotification, 10), cancelled: make(chan struct{})}
	selected := domain.ID("")
	app.agentFactory = func(_ acpclient.AgentConfig, id domain.ID) agentStart {
		selected = id
		return func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
			return fake, fake.updates, func() error { return nil }, nil
		}
	}
	return app, task, &selected, fake
}

func waitForAgentOutput(t *testing.T, screen *AgentScreen, text string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var output string
		screen.app.queueUpdate(func() { output = screen.Output.GetText(true) })
		if strings.Contains(output, text) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	var output string
	screen.app.queueUpdate(func() { output = screen.Output.GetText(true) })
	t.Fatalf("output %q does not contain %q", output, text)
}

func spinnerOperations(screen *AgentScreen) int {
	var operations int
	screen.app.queueUpdate(func() { operations = screen.app.spinnerOps })
	return operations
}

func waitForSpinnerOperations(t *testing.T, screen *AgentScreen, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if spinnerOperations(screen) == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("spinner operations = %d, want %d", spinnerOperations(screen), want)
}

func waitPermissionModal(t *testing.T, app *App) *tview.Modal {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var modal *tview.Modal
		app.queueUpdate(func() {
			name, page := app.Pages.GetFrontPage()
			if name == "agent-permission" {
				modal = page.(*tview.Modal)
			}
		})
		if modal != nil {
			return modal
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("permission modal was not shown")
	return nil
}
