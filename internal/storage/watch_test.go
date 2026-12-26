package storage

import (
	"context"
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
	directory := filepath.Join(root, ProjectDirName, EntitiesDirName)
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

func TestWatchProjectEmitsResourceEvents(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	persona := filepath.Join(root, ProjectDirName, UXDirName, PersonasDirName, "newcomer.yaml")
	nested := filepath.Join(root, ".agents", "skills", "ux-researcher", "references", "guide.md")
	if err := os.MkdirAll(filepath.Dir(persona), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(nested), 0o755); err != nil {
		t.Fatal(err)
	}
	watcher, err := WatchProjectOptions(t.Context(), root, WatchOptions{
		Debounce:     20 * time.Millisecond,
		ResourceDirs: []string{".tasking/ux/personas", ".agents/skills/ux-researcher"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watcher.Close() })

	if err := os.WriteFile(persona, []byte("id: newcomer\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	event := awaitWatchEvent(t, watcher)
	if event.Err != nil || event.Resource != ".tasking/ux/personas/newcomer.yaml" || event.Entity != nil || event.Document != nil || !IsResourceWatchEvent(event) || IsDocumentWatchEvent(event) {
		t.Fatalf("resource create event = %#v", event)
	}
	if !event.Version.Exists || event.Version.Digest == "" {
		t.Fatalf("resource event version = %#v", event.Version)
	}

	if err := os.WriteFile(persona, []byte("id: newcomer\nversion: 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	event = awaitWatchEvent(t, watcher)
	if event.Err != nil || event.Resource != ".tasking/ux/personas/newcomer.yaml" || event.Removed {
		t.Fatalf("resource update event = %#v", event)
	}

	if err := os.Remove(persona); err != nil {
		t.Fatal(err)
	}
	event = awaitWatchEvent(t, watcher)
	if event.Err != nil || !event.Removed || event.Resource != ".tasking/ux/personas/newcomer.yaml" {
		t.Fatalf("resource remove event = %#v", event)
	}

	if err := os.WriteFile(nested, []byte("# Guide\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	event = awaitWatchEvent(t, watcher)
	if event.Err != nil || event.Resource != ".agents/skills/ux-researcher/references/guide.md" {
		t.Fatalf("nested resource event = %#v", event)
	}
}

func TestWatchEventIDFromPath(t *testing.T) {
	id := domain.ID("TSK-01JEXAMPLE0000000000000")
	event := WatchEvent{Path: EntityPath("/project", id)}
	if got := WatchEventID(event); got != id {
		t.Fatalf("WatchEventID() = %s, want %s", got, id)
	}
}

func TestWatcherCloseWaitsForRunBeforeClosingFilesystem(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	filesystemClosed := make(chan struct{})
	watcher := &Watcher{
		cancel: cancel,
		done:   done,
		close: func() error {
			close(filesystemClosed)
			return nil
		},
	}
	started := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		close(started)
		result <- watcher.Close()
	}()
	<-started
	select {
	case <-filesystemClosed:
		t.Fatal("filesystem closed before watcher loop stopped")
	case <-time.After(100 * time.Millisecond):
	}
	close(done)
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("close watcher: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("watcher close did not finish")
	}
	select {
	case <-filesystemClosed:
	default:
		t.Fatal("filesystem was not closed")
	}
	if err := ctx.Err(); err == nil {
		t.Fatal("watcher context was not canceled")
	}
}

// TestWatchProjectRescansResourceDirectoriesCreatedAfterStart locks the fix
// for the watch-registration race: the watcher starts before
// .tasking/regressions exists, and the plan and run files are written
// immediately after the directories appear, so their creation can happen in
// the window before fsnotify starts watching the new directories. The
// debounced directory rescan must still emit both files.
func TestWatchProjectRescansResourceDirectoriesCreatedAfterStart(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	plan := regressionPlanFixture(t)
	run, err := domain.NewRegressionRun(plan.ID, plan.EntityID, "digest-1", []domain.RegressionCaseResult{
		{CaseID: plan.Cases[0].ID, Status: domain.RunStatusPass},
	}, "## Summary\n\nAll cases passed.", time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	planData, err := MarshalRegressionPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	runData, err := MarshalRegressionRun(run)
	if err != nil {
		t.Fatal(err)
	}

	watcher, err := WatchProjectOptions(t.Context(), root, WatchOptions{Debounce: 20 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watcher.Close() })

	if err := os.MkdirAll(filepath.Join(root, ProjectDirName, RegressionsDirName, RunsDirName), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ProjectDirName, RegressionsDirName, PlansDirName), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(RegressionRunPath(root, run.ID), runData, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(RegressionPlanPath(root, plan.ID), planData, 0o644); err != nil {
		t.Fatal(err)
	}

	seenPlan, seenRun := false, false
	for !seenPlan || !seenRun {
		event := awaitWatchEvent(t, watcher)
		if event.Err != nil {
			t.Fatalf("watch event error = %v (%#v)", event.Err, event)
		}
		if event.RegressionPlan != nil && event.RegressionPlan.ID == plan.ID {
			if event.Resource != ".tasking/regressions/plans/"+string(plan.ID)+".md" || event.Entity != nil || event.Document != nil || event.Removed {
				t.Fatalf("regression plan event = %#v", event)
			}
			seenPlan = true
		}
		if event.RegressionRun != nil && event.RegressionRun.ID == run.ID {
			if event.Resource != ".tasking/regressions/runs/"+string(run.ID)+".md" || event.Entity != nil || event.Document != nil || event.Removed {
				t.Fatalf("regression run event = %#v", event)
			}
			seenRun = true
		}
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

func TestWatcherIgnoresAtomicTemporaryResources(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, ProjectDirName, RegressionsDirName, RunsDirName)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	temporary, err := os.CreateTemp(directory, ".tasking-*.tmp")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		temporary.Close()
		os.Remove(temporary.Name())
	}()
	watcher := &Watcher{
		events: make(chan WatchEvent, 1), projectRoot: root, resourceDirs: []string{directory},
	}
	watcher.emitExisting(t.Context(), directory, true)
	watcher.emit(t.Context(), temporary.Name())
	select {
	case event := <-watcher.events:
		t.Fatalf("atomic temporary file produced an event: %#v", event)
	default:
	}
}

func TestWatchProjectEmitsTypedRegressionEvents(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	plan := regressionPlanFixture(t)
	if err := os.MkdirAll(filepath.Dir(RegressionPlanPath(root, plan.ID)), 0o755); err != nil {
		t.Fatal(err)
	}
	watcher, err := WatchProject(t.Context(), root, 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watcher.Close() })
	if _, err := WriteRegressionPlanAtomic(root, plan, nil); err != nil {
		t.Fatal(err)
	}
	for {
		event := awaitWatchEvent(t, watcher)
		if event.RegressionPlan == nil {
			continue
		}
		if event.Err != nil || event.RegressionPlan.ID != plan.ID || event.Entity != nil || event.Document != nil || !IsRegressionPlanWatchEvent(event) || IsRegressionRunWatchEvent(event) {
			t.Fatalf("regression plan event = %#v", event)
		}
		if WatchEventRegressionPlanID(event) != plan.ID || event.Resource != ".tasking/regressions/plans/"+string(plan.ID)+".md" {
			t.Fatalf("regression plan identity = %#v", event)
		}
		break
	}
}
