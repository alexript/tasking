package storage

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
)

func TestWriteFileAtomicAndNoOp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "entity.md")
	written, err := WriteFileAtomic(path, []byte("first"), nil)
	if err != nil || !written {
		t.Fatalf("written = %v, error = %v", written, err)
	}
	oldTime := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	written, err = WriteFileAtomic(path, []byte("first"), nil)
	if err != nil || written {
		t.Fatalf("no-op written = %v, error = %v", written, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(oldTime) {
		t.Fatalf("modification time changed: %v", info.ModTime())
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".tasking-") {
			t.Fatalf("temporary file remains: %s", entry.Name())
		}
	}
}

func TestRenameWithRetry(t *testing.T) {
	permission := &os.PathError{Op: "rename", Err: os.ErrPermission}
	t.Run("transient Windows access denied", func(t *testing.T) {
		attempts := 0
		var delays []time.Duration
		err := renameWithRetry("source", "target", true, func(string, string) error {
			attempts++
			if attempts < 4 {
				return permission
			}
			return nil
		}, func(delay time.Duration) { delays = append(delays, delay) })
		if err != nil || attempts != 4 {
			t.Fatalf("attempts = %d, error = %v", attempts, err)
		}
		want := []time.Duration{10 * time.Millisecond, 20 * time.Millisecond, 40 * time.Millisecond}
		if !reflect.DeepEqual(delays, want) {
			t.Fatalf("delays = %#v, want %#v", delays, want)
		}
	})
	t.Run("other platforms do not retry", func(t *testing.T) {
		attempts := 0
		err := renameWithRetry("source", "target", false, func(string, string) error {
			attempts++
			return permission
		}, func(time.Duration) { t.Fatal("unexpected sleep") })
		if !errors.Is(err, os.ErrPermission) || attempts != 1 {
			t.Fatalf("attempts = %d, error = %v", attempts, err)
		}
	})
	t.Run("persistent denial is bounded", func(t *testing.T) {
		attempts := 0
		sleeps := 0
		err := renameWithRetry("source", "target", true, func(string, string) error {
			attempts++
			return permission
		}, func(time.Duration) { sleeps++ })
		if !errors.Is(err, os.ErrPermission) || attempts != renameAttempts || sleeps != renameAttempts-1 {
			t.Fatalf("attempts = %d, sleeps = %d, error = %v", attempts, sleeps, err)
		}
	})
	t.Run("other errors do not retry", func(t *testing.T) {
		expected := errors.New("rename failed")
		attempts := 0
		err := renameWithRetry("source", "target", true, func(string, string) error {
			attempts++
			return expected
		}, func(time.Duration) { t.Fatal("unexpected sleep") })
		if !errors.Is(err, expected) || attempts != 1 {
			t.Fatalf("attempts = %d, error = %v", attempts, err)
		}
	})
}

func TestRenameFileAtomic(t *testing.T) {
	directory := t.TempDir()
	source := filepath.Join(directory, "old.lisp")
	target := filepath.Join(directory, "new.lisp")
	if err := os.WriteFile(source, []byte("source"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RenameFileAtomic(source, target); err != nil {
		t.Fatalf("RenameFileAtomic: %v", err)
	}
	if _, err := os.Stat(source); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("source still exists: %v", err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "source" {
		t.Fatalf("target content = %q, err = %v", data, err)
	}

	second := filepath.Join(directory, "second.lisp")
	if err := os.WriteFile(second, []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RenameFileAtomic(second, target); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("existing target error = %v, want version conflict", err)
	}
	for path, want := range map[string]string{second: "second", target: "source"} {
		if data, err := os.ReadFile(path); err != nil || string(data) != want {
			t.Fatalf("content after conflict at %s = %q, err = %v", path, data, err)
		}
	}
	if err := RenameFileAtomic(source, target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing source error = %v, want not exist", err)
	}
	if err := RenameFileAtomic(target, target); err == nil {
		t.Fatal("same-path rename: expected an error")
	}
	if err := RenameFileAtomic(second, filepath.Join(t.TempDir(), "other.lisp")); err == nil {
		t.Fatal("cross-directory rename: expected an error")
	}
}

func TestRenameFileAtomicConcurrentTarget(t *testing.T) {
	directory := t.TempDir()
	target := filepath.Join(directory, "target.lisp")
	const writers = 8
	errorsByWriter := make([]error, writers)
	var wait sync.WaitGroup
	for index := range writers {
		source := filepath.Join(directory, fmt.Sprintf("source-%d.lisp", index))
		if err := os.WriteFile(source, []byte(fmt.Sprintf("source-%d", index)), 0o644); err != nil {
			t.Fatal(err)
		}
		wait.Add(1)
		go func() {
			defer wait.Done()
			errorsByWriter[index] = RenameFileAtomic(source, target)
		}()
	}
	wait.Wait()
	succeeded := 0
	for index, err := range errorsByWriter {
		if err == nil {
			succeeded++
			continue
		}
		if !errors.Is(err, ErrVersionConflict) {
			t.Fatalf("writer %d error = %v, want version conflict", index, err)
		}
		if _, statErr := os.Stat(filepath.Join(directory, fmt.Sprintf("source-%d.lisp", index))); statErr != nil {
			t.Fatalf("losing source %d was removed: %v", index, statErr)
		}
	}
	if succeeded != 1 {
		t.Fatalf("successful renames = %d, want exactly one", succeeded)
	}
}

func TestWriteFileAtomicDetectsConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entity.md")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	version, err := FileVersion(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("external"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = WriteFileAtomic(path, []byte("local"), &version)
	if !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("error = %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "external" {
		t.Fatalf("content = %q", data)
	}
}

func TestWriteFileAtomicPreservesPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not preserve Unix permission bits")
	}
	path := filepath.Join(t.TempDir(), "entity.md")
	if _, err := WriteFileAtomic(path, []byte("first"), nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteFileAtomic(path, []byte("second"), nil); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode = %o, want 600", got)
	}
}

func TestWriteEntityAtomic(t *testing.T) {
	root := t.TempDir()
	entity, err := domain.NewEntity(domain.KindEpic, "Epic", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	written, err := WriteEntityAtomic(root, entity, nil)
	if err != nil || !written {
		t.Fatalf("written = %v, error = %v", written, err)
	}
	loaded, err := ReadEntityFile(EntityPath(root, entity.ID))
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != entity.ID {
		t.Fatalf("ID = %q", loaded.ID)
	}
}

func TestLockProjectDoesNotInitializeStorage(t *testing.T) {
	root := t.TempDir()
	if _, err := LockProject(context.Background(), root); !errors.Is(err, ErrNotInitialized) {
		t.Fatalf("lock error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ProjectDirName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf(".tasking was created: %v", err)
	}
}

func TestProjectLockAcrossProcesses(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "-test.run=^TestProjectLockHelperProcess$")
	command.Env = append(os.Environ(), "TASKING_LOCK_HELPER=1", "TASKING_LOCK_ROOT="+root)
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	locked := make(chan string, 1)
	go func() {
		line, err := bufio.NewReader(stdout).ReadString('\n')
		if err != nil {
			locked <- ""
			return
		}
		locked <- line
	}()
	select {
	case line := <-locked:
		if line != "locked\n" {
			t.Fatalf("helper lock output = %q", line)
		}
	case <-time.After(3 * time.Second):
		_ = command.Process.Kill()
		t.Fatal("helper did not acquire project lock")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	if _, err := LockProject(ctx, root); err == nil {
		t.Fatal("parent acquired lock held by another process")
	}
	wait := make(chan error, 1)
	go func() { wait <- command.Wait() }()
	select {
	case err := <-wait:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		_ = command.Process.Kill()
		t.Fatal("helper did not release project lock")
	}
	lock, err := LockProject(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatal(err)
	}
}

func TestProjectLockHelperProcess(t *testing.T) {
	if os.Getenv("TASKING_LOCK_HELPER") != "1" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	lock, err := LockProject(ctx, os.Getenv("TASKING_LOCK_ROOT"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("locked")
	time.Sleep(150 * time.Millisecond)
	if err := lock.Unlock(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func TestProjectLockExcludesCompetingWriter(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(root); err != nil {
		t.Fatal(err)
	}
	first, err := LockProject(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	_, err = LockProject(ctx, root)
	if err == nil {
		t.Fatal("competing lock succeeded")
	}
	if err := first.Unlock(); err != nil {
		t.Fatal(err)
	}
	second, err := LockProject(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Unlock(); err != nil {
		t.Fatal(err)
	}
}
