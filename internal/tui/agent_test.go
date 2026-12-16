package tui

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	acp "github.com/coder/acp-go-sdk"
	"github.com/gdamore/tcell/v2"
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
	screen.Cancel()
	waitForAgentOutput(t, screen, "cancelled")
	screen.Close()
	if app.activeAgent != nil {
		t.Fatal("agent screen was not closed")
	}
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
