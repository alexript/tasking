package tui

import (
	"errors"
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
