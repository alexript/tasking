package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

type externalSnapshot struct {
	entity    *domain.Entity
	document  *domain.Document
	version   storage.Version
	writtenAs string
}

func captureExternalSnapshot(t *testing.T, path string) externalSnapshot {
	t.Helper()
	version, err := storage.FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := externalSnapshot{version: version}
	if err := entityOrDocument(path, &snapshot); err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func entityOrDocument(path string, snapshot *externalSnapshot) error {
	if filepath.Base(filepath.Dir(path)) == storage.DocumentsDirName {
		document, err := storage.ReadDocumentFile(path)
		if err != nil {
			return err
		}
		snapshot.document = document
		return nil
	}
	entity, err := storage.ReadEntityFile(path)
	if err != nil {
		return err
	}
	snapshot.entity = entity
	return nil
}

func TestApplyExternalOutOfOrderEntityEventsMatchDisk(t *testing.T) {
	service := newTestService(t)
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err = service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: task.ID})
	if err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(service.Root(), task.ID)
	base, err := service.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	titles := map[string]string{"A": "Older snapshot", "B": "Newer snapshot"}
	snapshots := map[string]externalSnapshot{}
	for _, name := range []string{"A", "B"} {
		snapshot := base.Clone()
		if err := snapshot.Rename(titles[name]); err != nil {
			t.Fatal(err)
		}
		if _, err := storage.WriteEntityAtomic(service.Root(), snapshot, nil); err != nil {
			t.Fatal(err)
		}
		snapshots[name] = captureExternalSnapshot(t, path)
	}
	forward := storage.WatchEvent{Path: path, Entity: snapshots["B"].entity, Version: snapshots["B"].version}
	service.ApplyExternal(forward)
	service.ApplyExternal(forward)
	stale := storage.WatchEvent{Path: path, Entity: snapshots["A"].entity, Version: snapshots["A"].version}
	service.ApplyExternal(stale)

	entity, err := service.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if entity.Title != titles["B"] {
		t.Fatalf("out-of-order event overwrote newer disk content: %q", entity.Title)
	}
	version, err := service.Version(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	disk, err := storage.FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	if version != disk || version != snapshots["B"].version {
		t.Fatalf("tracked version = %#v, disk = %#v, newest snapshot = %#v", version, disk, snapshots["B"].version)
	}
	if got := service.Entities()[task.ID].Title; got != titles["B"] {
		t.Fatalf("index title = %q", got)
	}
}

func TestApplyExternalStaleRemovalKeepsDiskContent(t *testing.T) {
	service := newTestService(t)
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	story, err := service.Create(t.Context(), CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	if err != nil {
		t.Fatal(err)
	}
	task, err := service.Create(t.Context(), CreateInput{Kind: domain.KindTask, Title: "Task", ParentID: story.ID})
	if err != nil {
		t.Fatal(err)
	}
	path := storage.EntityPath(service.Root(), task.ID)
	service.ApplyExternal(storage.WatchEvent{Path: path, Removed: true})
	if _, err := service.Get(task.ID); err != nil {
		t.Fatalf("stale removal deleted a tracked entity: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	service.ApplyExternal(storage.WatchEvent{Path: path, Removed: true})
	if _, err := service.Get(task.ID); err == nil {
		t.Fatal("removed entity is still tracked")
	}
	service.ApplyExternal(storage.WatchEvent{Path: path, Removed: true})
	if _, err := service.Get(task.ID); err == nil {
		t.Fatal("duplicate removal restored the entity")
	}
}

func TestApplyExternalOutOfOrderDocumentEventsMatchDisk(t *testing.T) {
	service := newTestService(t)
	epic, err := service.Create(t.Context(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if err != nil {
		t.Fatal(err)
	}
	document, err := service.CreateDocument(t.Context(), DocumentCreateInput{EntityID: epic.ID, Title: "Notes", Content: "Initial"})
	if err != nil {
		t.Fatal(err)
	}
	path := storage.DocumentPath(service.Root(), document.ID)
	base, err := service.GetDocument(document.ID)
	if err != nil {
		t.Fatal(err)
	}
	contents := map[string]string{"A": "Older content", "B": "Newer content"}
	snapshots := map[string]externalSnapshot{}
	for _, name := range []string{"A", "B"} {
		snapshot := base.Clone()
		snapshot.Content = contents[name]
		if _, err := storage.WriteDocumentAtomic(service.Root(), snapshot, nil); err != nil {
			t.Fatal(err)
		}
		snapshots[name] = captureExternalSnapshot(t, path)
	}
	forward := storage.WatchEvent{Path: path, Document: snapshots["B"].document, Version: snapshots["B"].version}
	service.ApplyExternal(forward)
	stale := storage.WatchEvent{Path: path, Document: snapshots["A"].document, Version: snapshots["A"].version}
	service.ApplyExternal(stale)

	loaded, err := service.GetDocument(document.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Content != contents["B"] {
		t.Fatalf("out-of-order event overwrote newer disk content: %q", loaded.Content)
	}
	service.mu.RLock()
	version := service.project.DocumentVersions[document.ID]
	service.mu.RUnlock()
	disk, err := storage.FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	if version != disk || version != snapshots["B"].version {
		t.Fatalf("tracked version = %#v, disk = %#v, newest snapshot = %#v", version, disk, snapshots["B"].version)
	}
}
