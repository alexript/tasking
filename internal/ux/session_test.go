package ux

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/l10n"
)

type fakeSessionDriver struct {
	closed      atomic.Int32
	actions     atomic.Int32
	performErr  error
	snapshotErr error
	closeErr    error
}

func (d *fakeSessionDriver) Perform(context.Context, Action) error {
	d.actions.Add(1)
	return d.performErr
}

func (d *fakeSessionDriver) Snapshot(context.Context) (UXSnapshot, error) {
	if d.snapshotErr != nil {
		return UXSnapshot{}, d.snapshotErr
	}
	return UXSnapshot{Page: "main", Width: 80, Height: 24, Text: fmt.Sprintf("actions=%d", d.actions.Load())}, nil
}

func (d *fakeSessionDriver) Close(context.Context) error {
	d.closed.Add(1)
	return d.closeErr
}

func sessionScenario(maxSteps int) Scenario {
	return Scenario{ID: "scenario", MaxSteps: maxSteps, Fixture: Fixture{Version: CurrentFixtureVersion}}
}

func requireSessionCode(t *testing.T, err error, code string, target error) {
	t.Helper()
	var sessionErr *SessionError
	if !errors.As(err, &sessionErr) || sessionErr.Code != code || !errors.Is(err, target) {
		t.Fatalf("session error = %#v, %v; want %s", sessionErr, err, code)
	}
}

func TestSessionManagerLifecycleAndStepLimit(t *testing.T) {
	driver := &fakeSessionDriver{}
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
	started, err := manager.Start(t.Context(), sessionScenario(2), Persona{ID: "newcomer"}, SessionOptions{})
	if err != nil || started.ID == "" || started.Initial.Page != "main" || started.IdleTimeout != DefaultIdleTimeout {
		t.Fatalf("start = %#v, %v", started, err)
	}
	if _, err := manager.Start(t.Context(), sessionScenario(2), Persona{}, SessionOptions{}); err == nil {
		t.Fatal("second session started")
	} else {
		requireSessionCode(t, err, SessionActive, ErrSessionActive)
	}
	if _, err := manager.Action(t.Context(), started.ID, "", Action{Key: &KeyAction{Key: "Down"}}); err == nil {
		t.Fatal("empty expectation was accepted")
	} else {
		requireSessionCode(t, err, InvalidAction, ErrInvalidAction)
	}
	if _, err := manager.Action(t.Context(), started.ID, "invalid", Action{}); err == nil {
		t.Fatal("empty action was accepted")
	} else {
		requireSessionCode(t, err, InvalidAction, ErrInvalidAction)
	}
	for step := 1; step <= 2; step++ {
		actual, err := manager.Action(t.Context(), started.ID, "navigation changes", Action{Key: &KeyAction{Key: "Down"}})
		if err != nil || actual.Number != step || actual.Before == nil || actual.After == nil || actual.LimitReached != (step == 2) {
			t.Fatalf("step %d = %#v, %v", step, actual, err)
		}
	}
	if _, err := manager.Action(t.Context(), started.ID, "over limit", Action{Key: &KeyAction{Key: "Down"}}); err == nil {
		t.Fatal("step limit was not enforced")
	} else {
		requireSessionCode(t, err, StepLimit, ErrStepLimit)
	}
	finished, err := manager.Finish(t.Context(), started.ID)
	if err != nil || len(finished.Steps) != 2 || finished.EndReason != "finished" || driver.closed.Load() != 1 {
		t.Fatalf("finish = %#v, %v, closed = %d", finished, err, driver.closed.Load())
	}
	if _, err := manager.Action(t.Context(), started.ID, "after finish", Action{Key: &KeyAction{Key: "Down"}}); err == nil {
		t.Fatal("action after finish succeeded")
	} else {
		requireSessionCode(t, err, SessionFinished, ErrSessionFinished)
	}
	if repeated, err := manager.Finish(t.Context(), started.ID); err != nil || len(repeated.Steps) != 2 || driver.closed.Load() != 1 {
		t.Fatalf("second finish = %#v, %v, closed = %d", repeated, err, driver.closed.Load())
	}
	if _, err := manager.Finish(t.Context(), "UXS-unknown"); err == nil {
		t.Fatal("unknown session finished")
	} else {
		requireSessionCode(t, err, UnknownSession, ErrUnknownSession)
	}
	next, err := manager.Start(t.Context(), sessionScenario(1), Persona{}, SessionOptions{})
	if err != nil || next.ID == started.ID {
		t.Fatalf("next start = %#v, %v", next, err)
	}
	if err := manager.Shutdown(t.Context()); err != nil || driver.closed.Load() != 2 {
		t.Fatalf("shutdown = %v, closed = %d", err, driver.closed.Load())
	}
}

func TestSessionManagerPinsAndRestoresLocale(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	if err := l10n.SetLocale("ru-RU"); err != nil {
		t.Fatal(err)
	}
	driver := &fakeSessionDriver{}
	manager := NewSessionManager(func(_ context.Context, _ Scenario, _ Persona, _ SessionOptions) (SessionDriver, error) {
		return driver, nil
	})
	scenario := sessionScenario(1)
	scenario.Locale = "de-DE"
	started, err := manager.Start(t.Context(), scenario, Persona{ID: "newcomer"}, SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if started.Locale != "de-DE" {
		t.Fatalf("session locale = %q, want de-DE", started.Locale)
	}
	if got := l10n.Locale(); got != "de-DE" {
		t.Fatalf("active locale = %q, want de-DE", got)
	}
	finished, err := manager.Finish(t.Context(), started.ID)
	if err != nil || finished.Locale != "de-DE" {
		t.Fatalf("finish = %#v, %v", finished, err)
	}
	if got := l10n.Locale(); got != "ru-RU" {
		t.Fatalf("restored locale = %q, want ru-RU", got)
	}
}

func TestSessionManagerLocaleResolutionAndValidation(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	driver := &fakeSessionDriver{}
	factory := func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil }
	started, err := NewSessionManager(factory).Start(t.Context(), sessionScenario(1), Persona{}, SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if started.Locale != l10n.DefaultLocale {
		t.Fatalf("default session locale = %q, want %q", started.Locale, l10n.DefaultLocale)
	}
	manager := NewSessionManager(factory)
	if _, err := manager.Start(t.Context(), sessionScenario(1), Persona{}, SessionOptions{Locale: "unsupported-locale"}); err == nil {
		t.Fatal("unsupported locale was accepted")
	} else {
		requireSessionCode(t, err, InvalidAction, ErrInvalidAction)
	}
}

func TestSessionManagerIdleTimeoutAndCancellation(t *testing.T) {
	for _, test := range []struct {
		name       string
		cancel     bool
		wantReason string
	}{
		{name: "idle timeout", wantReason: "idle_timeout"},
		{name: "cancel", cancel: true, wantReason: "cancelled"},
	} {
		t.Run(test.name, func(t *testing.T) {
			driver := &fakeSessionDriver{}
			manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			started, err := manager.Start(ctx, sessionScenario(5), Persona{}, SessionOptions{IdleTimeout: 30 * time.Millisecond})
			if err != nil {
				t.Fatal(err)
			}
			if test.cancel {
				cancel()
			}
			deadline := time.Now().Add(2 * time.Second)
			for driver.closed.Load() == 0 && time.Now().Before(deadline) {
				time.Sleep(5 * time.Millisecond)
			}
			if driver.closed.Load() != 1 {
				t.Fatal("session resources were not released")
			}
			if _, active := manager.Active(); active {
				t.Fatal("finished session remains active")
			}
			requireFinishedMetadata := func(err error) {
				t.Helper()
				requireSessionCode(t, err, SessionFinished, ErrSessionFinished)
				var sessionErr *SessionError
				if !errors.As(err, &sessionErr) || sessionErr.EndReason != test.wantReason || sessionErr.ReportID != ReportIDForSession(started.ID) {
					t.Fatalf("finished session error = %#v, %v", sessionErr, err)
				}
			}
			_, err = manager.Action(t.Context(), started.ID, "after cleanup", Action{Key: &KeyAction{Key: "Down"}})
			requireFinishedMetadata(err)
			_, err = manager.Observe(t.Context(), started.ID, Observation{Expected: "Active", Actual: "Finished", Impact: "Late observation is rejected"})
			requireFinishedMetadata(err)
			finished, err := manager.Finish(t.Context(), started.ID)
			if err != nil || finished.EndReason != test.wantReason {
				t.Fatalf("finish after cleanup = %#v, %v", finished, err)
			}
		})
	}
}

func TestSessionManagerConcurrentCalls(t *testing.T) {
	var drivers atomic.Int32
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) {
		drivers.Add(1)
		return &fakeSessionDriver{}, nil
	})
	const callers = 20
	var wg sync.WaitGroup
	errorsCh := make(chan error, callers)
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := manager.Start(t.Context(), sessionScenario(callers), Persona{}, SessionOptions{})
			if err != nil && !errors.Is(err, ErrSessionActive) {
				errorsCh <- err
			}
		}()
	}
	wg.Wait()
	if drivers.Load() != 1 {
		t.Fatalf("driver factory calls = %d", drivers.Load())
	}
	started, _ := manager.Active()
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := manager.Action(t.Context(), started.ID, "concurrent action", Action{Key: &KeyAction{Key: "Down"}}); err != nil {
				errorsCh <- err
			}
		}()
	}
	wg.Wait()
	close(errorsCh)
	for err := range errorsCh {
		t.Fatal(err)
	}
	finished, err := manager.Finish(t.Context(), started.ID)
	if err != nil || len(finished.Steps) != callers {
		t.Fatalf("concurrent steps = %d, %v", len(finished.Steps), err)
	}
	for index, step := range finished.Steps {
		if step.Number != index+1 {
			t.Fatalf("step order = %#v", finished.Steps)
		}
	}
}

func TestSessionManagerFinishWithStoppedDriverEndsSession(t *testing.T) {
	driver := &fakeSessionDriver{}
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
	started, err := manager.Start(t.Context(), sessionScenario(1), Persona{}, SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	driver.snapshotErr = errors.New("UX application stopped")
	if _, err := manager.Finish(t.Context(), started.ID); err == nil {
		t.Fatal("stopped application finish was accepted")
	} else {
		requireSessionCode(t, err, TUIFailure, ErrTUIFailure)
	}
	if driver.closed.Load() != 1 {
		t.Fatalf("driver close calls = %d, want 1", driver.closed.Load())
	}
	if _, active := manager.Active(); active {
		t.Fatal("stopped session remains active")
	}
	if _, err := manager.Action(t.Context(), started.ID, "after stop", Action{Key: &KeyAction{Key: "Down"}}); err == nil {
		t.Fatal("action on stopped session succeeded")
	} else {
		requireSessionCode(t, err, SessionFinished, ErrSessionFinished)
	}
	completed, err := manager.Finish(t.Context(), started.ID)
	if err != nil || completed.EndReason != "tui_stopped" {
		t.Fatalf("repeated finish = %#v, %v", completed, err)
	}
	driver.snapshotErr = nil
	if next, err := manager.Start(t.Context(), sessionScenario(1), Persona{}, SessionOptions{}); err != nil || next.ID == started.ID {
		t.Fatalf("next start = %#v, %v", next, err)
	}
}

func TestSessionManagerMapsDriverFailures(t *testing.T) {
	factoryErr := errors.New("factory failed")
	manager := NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) {
		return nil, factoryErr
	})
	if _, err := manager.Start(t.Context(), sessionScenario(1), Persona{}, SessionOptions{}); err == nil {
		t.Fatal("factory failure was accepted")
	} else {
		requireSessionCode(t, err, TUIFailure, ErrTUIFailure)
	}
	driver := &fakeSessionDriver{performErr: errors.New("input failed"), closeErr: errors.New("close failed")}
	manager = NewSessionManager(func(context.Context, Scenario, Persona, SessionOptions) (SessionDriver, error) { return driver, nil })
	started, err := manager.Start(t.Context(), sessionScenario(1), Persona{}, SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Action(t.Context(), started.ID, "failure", Action{Key: &KeyAction{Key: "Down"}}); err == nil {
		t.Fatal("driver failure was accepted")
	} else {
		requireSessionCode(t, err, TUIFailure, ErrTUIFailure)
	}
	if _, err := manager.Finish(t.Context(), started.ID); err == nil {
		t.Fatal("close failure was accepted")
	} else {
		requireSessionCode(t, err, TUIFailure, ErrTUIFailure)
	}
}
