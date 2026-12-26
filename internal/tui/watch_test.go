package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

func TestExternalWatcherReloadsAndPreservesForm(t *testing.T) {
	app, task := newTestApp(t)
	app.queueUpdate = func(update func()) { update() }
	watcher, err := storage.WatchProject(t.Context(), app.Service.Root(), 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		app.consumeWatcher(watcher)
		close(done)
	}()
	form := app.ShowEdit(task.ID)
	form.title.SetText("Unsaved local title")
	external, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	title := "External title"
	if err := external.Update(t.Context(), task.ID, service.UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		entity, _ := app.Service.Get(task.ID)
		if entity != nil && entity.Title == title {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := watcher.Close(); err != nil {
		t.Fatal(err)
	}
	<-done
	entity, _ := app.Service.Get(task.ID)
	if entity.Title != title || !strings.Contains(app.Details.GetText(true), title) {
		t.Fatalf("external change was not displayed: %#v, details = %q", entity, app.Details.GetText(true))
	}
	indexed, _ := app.Index.Entity(task.ID)
	if indexed.Title != title {
		t.Fatalf("index title = %q", indexed.Title)
	}
	if app.activeForm != form || form.title.GetText() != "Unsaved local title" {
		t.Fatal("unsaved form was lost")
	}
	form.cancel()
}

func TestExternalConfigReloadUpdatesAgentActions(t *testing.T) {
	app, _ := newTestApp(t)
	updates := make(chan func(), 64)
	app.queueUpdate = func(update func()) { updates <- update }
	watcher, err := storage.WatchProject(t.Context(), app.Service.Root(), 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		app.consumeWatcher(watcher)
		close(done)
	}()
	defer func() {
		if err := watcher.Close(); err != nil {
			t.Fatal(err)
		}
		for {
			select {
			case update := <-updates:
				update()
			case <-done:
				return
			}
		}
	}()
	pumpUntil := func(check func() bool, message string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			select {
			case update := <-updates:
				update()
				continue
			default:
			}
			if check() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal(message)
	}
	configPath := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.ConfigFileName)
	writeConfig := func(content string) {
		t.Helper()
		if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeConfig("schema_version: 1\nagents:\n  external:\n    command: agent\n")
	pumpUntil(func() bool { return app.agentsAvailable() }, "external agent did not become available")
	if hints := app.Actions.Hints(); !strings.Contains(hints, app.Actions.Label(ActionAgent)) {
		t.Fatalf("external agent is not hinted: %q", hints)
	}
	writeConfig("schema_version: 1\n")
	pumpUntil(func() bool { return !app.agentsAvailable() }, "external agent did not become unavailable")
	if hints := app.Actions.Hints(); strings.Contains(hints, app.Actions.Label(ActionAgent)) {
		t.Fatalf("removed external agent remains hinted: %q", hints)
	}
}

func TestHandleExternalResourceEventDoesNotTouchEntityState(t *testing.T) {
	app, _ := newTestApp(t)
	app.flushSession()
	app.queueUpdate = func(update func()) { update() }
	before := len(app.Service.Entities())
	status := app.Status.GetText(false)

	app.handleExternal(storage.WatchEvent{
		Resource: ".tasking/ux/personas/newcomer.yaml",
		Version:  storage.Version{Digest: "abc", Exists: true},
	})
	if len(app.Service.Entities()) != before || app.Status.GetText(false) != status {
		t.Fatalf("resource event changed entity state: count %d -> %d, status %q -> %q", before, len(app.Service.Entities()), status, app.Status.GetText(false))
	}
	app.handleExternal(storage.WatchEvent{Resource: ".tasking/ux/personas/newcomer.yaml", Removed: true})
	if len(app.Service.Entities()) != before || app.Status.GetText(false) != status {
		t.Fatalf("removed resource event changed entity state")
	}
	app.handleExternal(storage.WatchEvent{Resource: ".tasking/ux/personas/newcomer.yaml", Err: errors.New("read failed")})
	if app.Status.GetText(false) == status {
		t.Fatalf("resource read failure was not reported: %q", app.Status.GetText(false))
	}
}
