package tui

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	acp "github.com/coder/acp-go-sdk"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var executablePath = os.Executable

const (
	ActionAgent        ActionID = "agent.open"
	ActionProjectAgent ActionID = "agent.project"
	ActionPickWork     ActionID = "agent.pick-work"
)

type promptSession interface {
	Prompt(context.Context, string) (acp.PromptResponse, error)
	Cancel(context.Context) error
}

type agentStart func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error)

type AgentScreen struct {
	app              *App
	Layout           *tview.Flex
	Output           *tview.TextView
	Prompt           *tview.InputField
	ctx              context.Context
	cancel           context.CancelFunc
	start            agentStart
	ready            chan struct{}
	once             sync.Once
	mu               sync.Mutex
	session          promptSession
	close            func() error
	connectionCtx    context.Context
	connectionCancel context.CancelFunc
	generation       uint64
}

func (a *App) registerAgentAction() {
	actions := []Action{
		{ID: ActionAgent, Label: "agent for entity", Keys: []KeyBinding{runeBinding('A')}, Run: func() {
			a.chooseAgent(a.ShowAgent)
		}},
		{ID: ActionProjectAgent, Label: "agent for project", Keys: []KeyBinding{runeBinding('P')}, Run: func() {
			a.chooseAgent(a.ShowProjectAgent)
		}},
		{ID: ActionPickWork, Label: "agent for recommended work", Keys: []KeyBinding{runeBinding('W')}, Run: func() {
			a.chooseAgent(a.showRecommendedAgent)
		}},
	}
	for _, action := range actions {
		if err := a.Actions.Register(action); err != nil {
			panic(err)
		}
	}
}

func (a *App) chooseAgent(open func(acpclient.AgentConfig) *AgentScreen) {
	agents, err := acpclient.AgentsFromConfig(a.Config)
	if err != nil || len(agents) == 0 {
		if err == nil {
			err = fmt.Errorf("no ACP agents configured")
		}
		a.setError(err)
		return
	}
	names := make([]string, 0, len(agents))
	for name := range agents {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 1 {
		open(agents[names[0]])
		return
	}
	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true).SetTitle(" Select ACP agent ")
	for _, name := range names {
		list.AddItem(tview.Escape(name), "", 0, nil)
	}
	list.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		if index < 0 || index >= len(names) {
			return
		}
		a.closeAgentSelection()
		open(agents[names[index]])
	})
	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			a.closeAgentSelection()
			return nil
		}
		return event
	})
	a.agentSelection = list
	a.Pages.AddAndSwitchToPage("agent-selection", list, true)
	a.Application.SetFocus(list)
}

func (a *App) closeAgentSelection() {
	a.agentSelection = nil
	a.Pages.RemovePage("agent-selection")
	a.Pages.SwitchToPage("main")
	a.Application.SetFocus(a.Tree)
}

func (a *App) ShowAgent(config acpclient.AgentConfig) *AgentScreen {
	return a.showAgentForEntity(config, a.selected)
}

func (a *App) ShowProjectAgent(config acpclient.AgentConfig) *AgentScreen {
	return a.showAgentForEntity(config, "")
}

func (a *App) showAgentForEntity(config acpclient.AgentConfig, id domain.ID) *AgentScreen {
	screen := a.showAgentStart(a.agentFactory(config, id))
	screen.Output.SetTitle(" ACP agent: " + tview.Escape(config.Name) + " ")
	return screen
}

func (a *App) showRecommendedAgent(config acpclient.AgentConfig) *AgentScreen {
	recommendation, err := a.Service.PickWork(service.PickWorkInput{})
	if err != nil {
		a.setError(err)
		return nil
	}
	if recommendation.Selected == nil {
		a.showBlockedWork(recommendation)
		return nil
	}
	selected := recommendation.Selected
	screen := a.showAgentForEntity(config, selected.ID)
	screen.append(fmt.Sprintf("Recommended %s %s: priority %d, no blocking dependencies, unblocks %d entities (%d directly)\n",
		selected.ID, selected.Title, recommendation.Reason.Priority,
		recommendation.Reason.TransitivelyUnblockedCount, recommendation.Reason.DirectlyUnblockedCount))
	return screen
}

func (a *App) showBlockedWork(recommendation service.PickWorkResult) *tview.TextView {
	var text strings.Builder
	text.WriteString("No ready work candidates.\n\n")
	if len(recommendation.BlockedCandidates) == 0 {
		text.WriteString("No blocked candidates. Create or reopen work to continue.\n")
	}
	for _, candidate := range recommendation.BlockedCandidates {
		entity := candidate.Entity
		fmt.Fprintf(&text, "%s %s · priority %d\n", entity.ID, tview.Escape(entity.Title), entity.Priority)
		fmt.Fprintf(&text, "  blocked by: %v\n", candidate.BlockingDependencies)
	}
	filters := recommendation.Reason.AppliedFilters
	fmt.Fprintf(&text, "\nApplied filters:\n  ancestor: %s\n  kinds: %v\n  excluded: %v\n",
		filters.AncestorID, filters.Kinds, filters.ExcludeIDs)
	view := tview.NewTextView().SetWrap(true)
	view.SetBorder(true).SetTitle(" No ready work ")
	view.SetText(text.String())
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			a.Pages.RemovePage("blocked-work")
			a.Pages.SwitchToPage("main")
			a.Application.SetFocus(a.Tree)
			return nil
		}
		return event
	})
	a.Pages.AddAndSwitchToPage("blocked-work", view, true)
	a.Application.SetFocus(view)
	return view
}

func (a *App) startAgentSession(config acpclient.AgentConfig, id domain.ID) agentStart {
	return func(ctx context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
		executable, err := executablePath()
		if err != nil {
			return nil, nil, nil, fmt.Errorf("locate tasking executable: %w", err)
		}
		servers := acpclient.TaskingMCPServers(executable, a.Service.Root())
		agent, err := acpclient.StartSecure(ctx, config, a.Service.Root(), a.authorizeAgent)
		if err != nil {
			return nil, nil, nil, err
		}
		session, err := agent.NewSession(ctx, a.Service.Root(), servers)
		if err != nil {
			agent.Close()
			return nil, nil, nil, err
		}
		contextText := ""
		if id != "" {
			contextText, err = acpclient.EntityContext(a.Service, id, false)
			if err != nil {
				agent.Close()
				return nil, nil, nil, err
			}
		}
		return &contextPromptSession{Session: session, context: contextText}, agent.Handler.Updates(), agent.Close, nil
	}
}

func (a *App) showAgentStart(start agentStart) *AgentScreen {
	ctx, cancel := context.WithCancel(context.Background())
	screen := &AgentScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow), Output: tview.NewTextView(),
		Prompt: tview.NewInputField(), ctx: ctx, cancel: cancel, start: start, ready: make(chan struct{}),
	}
	screen.Output.SetBorder(true)
	screen.Output.SetTitle(" ACP agent ")
	screen.Output.SetWrap(true)
	screen.Prompt.SetLabel("Prompt: ").SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			screen.Send()
		}
	})
	screen.Layout.AddItem(screen.Output, 0, 1, false).AddItem(screen.Prompt, 1, 0, true).
		AddItem(tview.NewTextView().SetText(" Enter send · Ctrl-X cancel · Ctrl-R reconnect · Esc close "), 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		if event.Key() == tcell.KeyCtrlX {
			screen.Cancel()
			return nil
		}
		if event.Key() == tcell.KeyCtrlR {
			screen.Reconnect()
			return nil
		}
		return event
	})
	a.activeAgent = screen
	a.Pages.AddAndSwitchToPage("agent", screen.Layout, true)
	a.Application.SetFocus(screen.Prompt)
	go screen.open()
	return screen
}

func (s *AgentScreen) open() {
	s.mu.Lock()
	s.generation++
	generation := s.generation
	connectionCtx, connectionCancel := context.WithCancel(s.ctx)
	s.connectionCtx, s.connectionCancel = connectionCtx, connectionCancel
	s.session, s.close = nil, nil
	s.mu.Unlock()

	s.app.beginOperation()
	session, updates, closeAgent, err := s.start(connectionCtx)
	s.app.endOperation()
	if err != nil {
		connectionCancel()
		s.mu.Lock()
		current := s.generation == generation && s.ctx.Err() == nil
		s.mu.Unlock()
		if current {
			s.append("Error: " + err.Error() + "; Ctrl-R reconnect\n")
		}
		s.once.Do(func() { close(s.ready) })
		return
	}
	s.mu.Lock()
	if s.generation != generation || s.ctx.Err() != nil {
		s.mu.Unlock()
		connectionCancel()
		_ = closeAgent()
		s.once.Do(func() { close(s.ready) })
		return
	}
	s.session, s.close = session, closeAgent
	s.mu.Unlock()
	s.once.Do(func() { close(s.ready) })
	s.append("Agent connected\n")
	for {
		select {
		case <-connectionCtx.Done():
			return
		case update, ok := <-updates:
			if !ok {
				s.disconnect(generation)
				return
			}
			s.append(formatSessionUpdate(update))
		}
	}
}

func (s *AgentScreen) disconnect(generation uint64) {
	s.mu.Lock()
	current := s.generation == generation && s.ctx.Err() == nil
	if current {
		s.session = nil
	}
	s.mu.Unlock()
	if current {
		s.append("Agent disconnected; Ctrl-R reconnect\n")
	}
}

func (s *AgentScreen) Send() {
	text := strings.TrimSpace(s.Prompt.GetText())
	if text == "" {
		return
	}
	s.mu.Lock()
	session, connectionCtx := s.session, s.connectionCtx
	s.mu.Unlock()
	if session == nil {
		s.append("Agent is not ready; Ctrl-R reconnect\n")
		return
	}
	s.Prompt.SetText("")
	s.append("> " + text + "\n")
	s.app.beginOperation()
	go func() {
		defer s.app.endOperation()
		response, err := session.Prompt(connectionCtx, text)
		if err != nil {
			s.append("Error: " + err.Error() + "\n")
			return
		}
		s.append("[" + string(response.StopReason) + "]\n")
	}()
}

func (s *AgentScreen) Cancel() {
	s.mu.Lock()
	session, connectionCtx := s.session, s.connectionCtx
	s.mu.Unlock()
	if session != nil {
		go session.Cancel(connectionCtx)
	}
}

func (s *AgentScreen) Reconnect() {
	if s.ctx.Err() != nil {
		return
	}
	s.mu.Lock()
	s.generation++
	connectionCancel, closeAgent := s.connectionCancel, s.close
	s.session, s.close, s.connectionCancel = nil, nil, nil
	s.mu.Unlock()
	if connectionCancel != nil {
		connectionCancel()
	}
	if closeAgent != nil {
		go closeAgent()
	}
	s.append("Reconnecting agent\n")
	go s.open()
}

func (s *AgentScreen) shutdown() {
	s.cancel()
	s.mu.Lock()
	s.generation++
	connectionCancel, closeAgent := s.connectionCancel, s.close
	s.session, s.close, s.connectionCancel = nil, nil, nil
	s.mu.Unlock()
	if connectionCancel != nil {
		connectionCancel()
	}
	if closeAgent != nil {
		_ = closeAgent()
	}
}

func (s *AgentScreen) Close() {
	go s.shutdown()
	s.app.activeAgent = nil
	s.app.Pages.RemovePage("agent")
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}

func (s *AgentScreen) append(text string) {
	if text == "" {
		return
	}
	s.app.queueUpdate(func() { s.Output.SetText(s.Output.GetText(true) + text) })
}

func (a *App) authorizeAgent(ctx context.Context, request acpclient.PermissionRequest) (bool, error) {
	a.permissionMu.Lock()
	defer a.permissionMu.Unlock()
	decision := make(chan bool, 1)
	a.queueUpdate(func() {
		text := fmt.Sprintf("Allow %s?\n%s\n%s", request.Operation, request.Path, request.Detail)
		modal := tview.NewModal().SetText(text).AddButtons([]string{"Allow", "Deny"})
		modal.SetDoneFunc(func(index int, _ string) {
			a.Pages.RemovePage("agent-permission")
			a.Pages.SwitchToPage("agent")
			decision <- index == 0
		})
		a.Pages.AddAndSwitchToPage("agent-permission", modal, true)
		a.Application.SetFocus(modal)
	})
	select {
	case allowed := <-decision:
		return allowed, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

type contextPromptSession struct {
	*acpclient.Session
	context string
}

func (s *contextPromptSession) Prompt(ctx context.Context, text string) (acp.PromptResponse, error) {
	if s.context != "" {
		text = s.context + "\n\nUser request:\n" + text
	}
	return s.Session.Prompt(ctx, text)
}

func formatSessionUpdate(update acp.SessionNotification) string {
	if chunk := update.Update.AgentMessageChunk; chunk != nil && chunk.Content.Text != nil {
		return chunk.Content.Text.Text + "\n"
	}
	if thought := update.Update.AgentThoughtChunk; thought != nil && thought.Content.Text != nil {
		return "[thought] " + thought.Content.Text.Text + "\n"
	}
	if call := update.Update.ToolCall; call != nil {
		return "[tool] " + call.Title + "\n"
	}
	if update.Update.ToolCallUpdate != nil {
		return "[tool update]\n"
	}
	return ""
}
