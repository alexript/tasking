package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
)

// DefaultLockWait bounds how long a writer waits for the project flock
// before failing with a structured "lock busy" error.
const DefaultLockWait = 5 * time.Second

// ErrLockBusy reports that the project lock was still held after the
// configured waiting period. The operation can be retried once the current
// holder releases the lock.
var ErrLockBusy = errors.New("project lock is busy")

type ProjectLock struct {
	file *flock.Flock
}

func LockProject(ctx context.Context, projectRoot string) (*ProjectLock, error) {
	return LockProjectWait(ctx, projectRoot, DefaultLockWait)
}

// LockProjectWait acquires the project flock. A positive wait bounds the
// waiting time; wait <= 0 keeps waiting until the context is cancelled.
func LockProjectWait(ctx context.Context, projectRoot string, wait time.Duration) (*ProjectLock, error) {
	directory := filepath.Join(projectRoot, ProjectDirName)
	if _, err := os.Stat(directory); errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNotInitialized, projectRoot)
	} else if err != nil {
		return nil, fmt.Errorf("stat tasking directory: %w", err)
	}
	waitCtx := ctx
	cancel := func() {}
	if wait > 0 {
		waitCtx, cancel = context.WithTimeout(ctx, wait)
	}
	defer cancel()
	file := flock.New(filepath.Join(directory, ".lock"))
	locked, err := file.TryLockContext(waitCtx, 10*time.Millisecond)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return nil, fmt.Errorf("%w: retry after the holder releases the lock in %s", ErrLockBusy, directory)
		}
		return nil, fmt.Errorf("lock project: %w", err)
	}
	if !locked {
		return nil, fmt.Errorf("lock project: %w", waitCtx.Err())
	}
	return &ProjectLock{file: file}, nil
}

func (l *ProjectLock) Unlock() error {
	if l == nil || l.file == nil {
		return nil
	}
	if err := l.file.Unlock(); err != nil {
		return fmt.Errorf("unlock project: %w", err)
	}
	return nil
}
