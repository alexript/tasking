package storage

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func newLockTestRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestLockProjectWaitReturnsLockBusy(t *testing.T) {
	root := newLockTestRoot(t)
	holder, err := LockProject(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Unlock()
	start := time.Now()
	_, err = LockProjectWait(context.Background(), root, 50*time.Millisecond)
	if !errors.Is(err, ErrLockBusy) {
		t.Fatalf("lock error = %v", err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("busy error leaks the internal deadline: %v", err)
	}
	if !strings.Contains(err.Error(), "retry") {
		t.Fatalf("busy error lacks a retry hint: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("bounded wait took %v", elapsed)
	}
	if err := holder.Unlock(); err != nil {
		t.Fatal(err)
	}
	lock, err := LockProjectWait(context.Background(), root, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatal(err)
	}
}

func TestLockProjectWaitSucceedsAfterRelease(t *testing.T) {
	root := newLockTestRoot(t)
	holder, err := LockProject(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(40 * time.Millisecond)
		_ = holder.Unlock()
	}()
	lock, err := LockProjectWait(context.Background(), root, 3*time.Second)
	if err != nil {
		t.Fatalf("lock after release = %v", err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatal(err)
	}
}

func TestLockProjectUnlimitedWaitHonorsContext(t *testing.T) {
	root := newLockTestRoot(t)
	holder, err := LockProject(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(60 * time.Millisecond)
		cancel()
	}()
	_, err = LockProjectWait(ctx, root, 0)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled wait error = %v", err)
	}
	if errors.Is(err, ErrLockBusy) {
		t.Fatalf("unlimited wait reported lock busy: %v", err)
	}
}

func TestLockProjectPreservesCallerContextError(t *testing.T) {
	root := newLockTestRoot(t)
	holder, err := LockProject(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	_, err = LockProject(ctx, root)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("caller deadline error = %v", err)
	}
	if errors.Is(err, ErrLockBusy) {
		t.Fatalf("caller deadline reported as lock busy: %v", err)
	}
}
