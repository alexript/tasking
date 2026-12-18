package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestWatchProjectDebounceCreateRemoveAndClose(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	entity, err := domain.NewEntity(domain.KindTask, "Initial", "STO-01JEXAMPLE0000000000000", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteEntityAtomic(root, entity, nil); err != nil {
		t.Fatal(err)
	}
	watcher, err := WatchProject(t.Context(), root, 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watcher.Close() })

	entity.Title = "First update"
	if _, err := WriteEntityAtomic(root, entity, nil); err != nil {
		t.Fatal(err)
	}
	entity.Title = "Debounced update"
	if _, err := WriteEntityAtomic(root, entity, nil); err != nil {
		t.Fatal(err)
	}
	event := awaitWatchEvent(t, watcher)
	if event.Err != nil || event.Entity == nil || event.Entity.Title != "Debounced update" {
		title := ""
		if event.Entity != nil {
			title = event.Entity.Title
		}
		t.Fatalf("debounced event title = %q, event = %#v", title, event)
	}
	if WatchEventID(event) != entity.ID {
		t.Fatalf("event ID = %s", WatchEventID(event))
	}
	select {
	case unexpected := <-watcher.Events():
		t.Fatalf("unexpected extra write event: %#v", unexpected)
	case <-time.After(600 * time.Millisecond):
	}

	if err := os.Remove(EntityPath(root, entity.ID)); err != nil {
		t.Fatal(err)
	}
	event = awaitWatchEvent(t, watcher)
	if event.Err != nil || !event.Removed || WatchEventID(event) != entity.ID {
		t.Fatalf("remove event = %#v", event)
	}
	entity.Title = "Recreated"
	if _, err := WriteEntityAtomic(root, entity, nil); err != nil {
		t.Fatal(err)
	}
	event = awaitWatchEvent(t, watcher)
	if event.Err != nil || event.Entity == nil || event.Entity.Title != "Recreated" || event.Removed {
		t.Fatalf("create event = %#v", event)
	}
	if !event.Version.Exists || event.Version.Digest == "" {
		t.Fatalf("event version = %#v", event.Version)
	}

	if err := watcher.Close(); err != nil {
		t.Fatal(err)
	}
	if _, open := <-watcher.Events(); open {
		t.Fatal("events channel remains open after Close")
	}
	if err := watcher.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestWatchProjectResubscribesToRecreatedDirectory(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	watcher, err := WatchProject(t.Context(), root, 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watcher.Close() })
	directory := filepath.Join(root, ".tasking", "entities")
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	entity, err := domain.NewEntity(domain.KindEpic, "After recreate", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteEntityAtomic(root, entity, nil); err != nil {
		t.Fatal(err)
	}
	for {
		event := awaitWatchEvent(t, watcher)
		if event.Entity != nil && event.Entity.ID == entity.ID {
			if event.Entity.Title != "After recreate" {
				t.Fatalf("recreated entity = %#v", event.Entity)
			}
			break
		}
	}
}

func TestWatchEventIDFromPath(t *testing.T) {
	id := domain.ID("TSK-01JEXAMPLE0000000000000")
	event := WatchEvent{Path: EntityPath("/project", id)}
	if got := WatchEventID(event); got != id {
		t.Fatalf("WatchEventID() = %s, want %s", got, id)
	}
}

func awaitWatchEvent(t *testing.T, watcher *Watcher) WatchEvent {
	t.Helper()
	select {
	case event, open := <-watcher.Events():
		if !open {
			t.Fatal("watcher closed unexpectedly")
		}
		return event
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for watch event")
		return WatchEvent{}
	}
}
