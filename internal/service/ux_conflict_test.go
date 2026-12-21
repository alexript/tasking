package service

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/testutil"
)

func TestUXResourceConflictCarriesExternalContent(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	path := ".tasking/ux/personas/newcomer.yaml"
	if err := service.WriteUXResources(t.Context(), []UXResourceInput{{Path: path, Content: []byte("id: newcomer\nversion: 1\n")}}); err != nil {
		t.Fatal(err)
	}
	resolved := filepath.Join(service.Root(), filepath.FromSlash(path))
	version, err := storage.FileVersion(resolved)
	if err != nil {
		t.Fatal(err)
	}
	external := []byte("id: newcomer\nversion: 2\nname: External\n")
	if err := os.WriteFile(resolved, external, 0o644); err != nil {
		t.Fatal(err)
	}
	err = service.WriteUXResources(t.Context(), []UXResourceInput{
		{Path: path, Content: []byte("id: newcomer\nversion: 9\n"), ExpectedVersion: &version},
	})
	if !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("conflict error = %v", err)
	}
	var conflict *storage.ResourceConflict
	if !errors.As(err, &conflict) {
		t.Fatalf("conflict error type = %T", err)
	}
	if conflict.Path != path {
		t.Fatalf("conflict path = %q, want %q", conflict.Path, path)
	}
	if conflict.Expected != version || !conflict.External.Exists {
		t.Fatalf("conflict versions = expected %#v, external %#v", conflict.Expected, conflict.External)
	}
	if string(conflict.Content) != string(external) {
		t.Fatalf("conflict external content = %q", conflict.Content)
	}
}

func TestReadUXResourceReturnsVersionedSnapshot(t *testing.T) {
	base := newTestService(t)
	service, err := OpenWithCommitter(base.Root(), &testutil.FakeCommitter{}, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	path := ".tasking/ux/scenarios/explore.yaml"
	if err := service.WriteUXResources(t.Context(), []UXResourceInput{{Path: path, Content: []byte(scenarioTestYAML)}}); err != nil {
		t.Fatal(err)
	}
	snapshot, err := service.ReadUXResource(path)
	if err != nil || snapshot.Path != path || string(snapshot.Content) != scenarioTestYAML || !snapshot.Version.Exists {
		t.Fatalf("snapshot = %#v, %v", snapshot, err)
	}
	external := []byte("id: explore\nversion: 2\n")
	if err := os.WriteFile(filepath.Join(service.Root(), filepath.FromSlash(path)), external, 0o644); err != nil {
		t.Fatal(err)
	}
	reloaded, err := service.ReadUXResource(path)
	if err != nil || string(reloaded.Content) != string(external) || reloaded.Version == snapshot.Version {
		t.Fatalf("reloaded snapshot = %#v, %v", reloaded, err)
	}
	if _, err := service.ReadUXResource("../outside.yaml"); err == nil {
		t.Fatal("unmanaged read was accepted")
	}
	missing, err := service.ReadUXResource(".tasking/ux/scenarios/missing.yaml")
	if err != nil || missing.Content != nil || missing.Version.Exists {
		t.Fatalf("missing snapshot = %#v, %v", missing, err)
	}
}

func TestForceWriteUXResourcesOverwritesAfterConflict(t *testing.T) {
	base := newTestService(t)
	fake := &testutil.FakeCommitter{}
	service, err := OpenWithCommitter(base.Root(), fake, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	path := ".tasking/ux/personas/newcomer.yaml"
	if err := service.WriteUXResources(t.Context(), []UXResourceInput{{Path: path, Content: []byte("id: newcomer\nversion: 1\n")}}); err != nil {
		t.Fatal(err)
	}
	resolved := filepath.Join(service.Root(), filepath.FromSlash(path))
	version, err := storage.FileVersion(resolved)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(resolved, []byte("external"), 0o644); err != nil {
		t.Fatal(err)
	}
	stale := []UXResourceInput{{Path: path, Content: []byte("stale"), ExpectedVersion: &version}}
	if err := service.WriteUXResources(t.Context(), stale); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("stale write error = %v", err)
	}
	if err := service.ForceWriteUXResources(t.Context(), []UXResourceInput{{Path: path, Content: []byte("external")}}); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 1)
	if err := service.ForceWriteUXResources(t.Context(), []UXResourceInput{{Path: path, Content: []byte("forced")}}); err != nil {
		t.Fatal(err)
	}
	assertCommitCount(t, fake, 2)
	content, err := os.ReadFile(resolved)
	if err != nil || string(content) != "forced" {
		t.Fatalf("forced resource = %q, %v", content, err)
	}
}

func TestApplyExternalIgnoresResourceEvents(t *testing.T) {
	service := newTestService(t)
	entities := len(service.Entities())
	service.ApplyExternal(storage.WatchEvent{
		Resource: ".tasking/ux/personas/newcomer.yaml",
		Version:  storage.Version{Digest: "abc", Exists: true},
	})
	service.ApplyExternal(storage.WatchEvent{
		Resource: ".tasking/ux/personas/newcomer.yaml",
		Removed:  true,
	})
	if len(service.Entities()) != entities {
		t.Fatalf("entity count changed by resource event: %d -> %d", entities, len(service.Entities()))
	}
}
