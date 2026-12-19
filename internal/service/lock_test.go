package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func lockWaitConfig(t *testing.T, seconds int) *config.Config {
	t.Helper()
	cfg, err := config.LoadIsolated(config.Default(), "", map[string]any{
		"lock": map[string]any{"project_wait_seconds": seconds},
	})
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestServiceWriteReportsLockBusy(t *testing.T) {
	base := newTestService(t)
	svc, err := OpenWithCommitter(base.Root(), nil, lockWaitConfig(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	holder, err := storage.LockProject(context.Background(), base.Root())
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Unlock()
	start := time.Now()
	_, err = svc.Create(context.Background(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	if !errors.Is(err, storage.ErrLockBusy) {
		t.Fatalf("create error = %v", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("lock wait took %v", elapsed)
	}
	if err := holder.Unlock(); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(context.Background(), CreateInput{Kind: domain.KindEpic, Title: "Epic"}); err != nil {
		t.Fatal(err)
	}
}

type lockProbeCommitter struct {
	root    string
	mu      sync.Mutex
	probed  bool
	probe   chan error
	blocked chan struct{}
	release chan struct{}
}

func (c *lockProbeCommitter) Commit(ctx context.Context, request domain.CommitRequest) (domain.CommitResult, error) {
	c.mu.Lock()
	first := !c.probed
	c.probed = true
	c.mu.Unlock()
	if !first {
		return domain.CommitResult{}, nil
	}
	_, err := storage.LockProjectWait(ctx, c.root, 100*time.Millisecond)
	c.probe <- err
	close(c.blocked)
	<-c.release
	return domain.CommitResult{}, nil
}

func TestCommitRunsWhileProjectLockHeldAndSerializesWriters(t *testing.T) {
	base := newTestService(t)
	committer := &lockProbeCommitter{
		root:    base.Root(),
		probe:   make(chan error, 1),
		blocked: make(chan struct{}),
		release: make(chan struct{}),
	}
	svc, err := OpenWithCommitter(base.Root(), committer, lockWaitConfig(t, 2))
	if err != nil {
		t.Fatal(err)
	}
	first := make(chan error, 1)
	go func() {
		_, err := svc.Create(context.Background(), CreateInput{Kind: domain.KindEpic, Title: "Epic"})
		first <- err
	}()
	select {
	case <-committer.blocked:
	case <-time.After(3 * time.Second):
		t.Fatal("commit was not reached")
	}
	select {
	case probe := <-committer.probe:
		if !errors.Is(probe, storage.ErrLockBusy) {
			t.Fatalf("project lock probe during commit = %v", probe)
		}
	case <-time.After(time.Second):
		t.Fatal("probe result is missing")
	}
	second := make(chan error, 1)
	go func() {
		_, err := svc.Create(context.Background(), CreateInput{Kind: domain.KindEpic, Title: "Second epic"})
		second <- err
	}()
	select {
	case err := <-second:
		t.Fatalf("second writer was not serialized behind the commit: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	close(committer.release)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if err := <-second; err != nil {
		t.Fatal(err)
	}
}

func TestApplyConfigRejectsInvalidLockWait(t *testing.T) {
	base := newTestService(t)
	cfg := config.Default()
	cfg.Values["lock"] = map[string]any{"project_wait_seconds": -1}
	if err := base.ApplyConfig(cfg); err == nil {
		t.Fatal("negative lock wait accepted")
	}
}
