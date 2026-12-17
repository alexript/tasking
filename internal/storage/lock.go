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

type ProjectLock struct {
	file *flock.Flock
}

func LockProject(ctx context.Context, projectRoot string) (*ProjectLock, error) {
	directory := filepath.Join(projectRoot, ".tasking")
	if _, err := os.Stat(directory); errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNotInitialized, projectRoot)
	} else if err != nil {
		return nil, fmt.Errorf("stat tasking directory: %w", err)
	}
	file := flock.New(filepath.Join(directory, ".lock"))
	locked, err := file.TryLockContext(ctx, 10*time.Millisecond)
	if err != nil {
		return nil, fmt.Errorf("lock project: %w", err)
	}
	if !locked {
		return nil, fmt.Errorf("lock project: %w", ctx.Err())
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
