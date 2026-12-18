package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/fsnotify/fsnotify"
)

type WatchEvent struct {
	Path     string
	Entity   *domain.Entity
	Document *domain.Document
	Version  Version
	Removed  bool
	Err      error
}

type Watcher struct {
	events chan WatchEvent
	cancel context.CancelFunc
	close  func() error
	done   chan struct{}
	once   sync.Once
}

func WatchProject(parent context.Context, projectRoot string, debounce time.Duration) (*Watcher, error) {
	if debounce <= 0 {
		debounce = 100 * time.Millisecond
	}
	filesystem, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	directory := filepath.Join(projectRoot, ".tasking", "entities")
	if err := filesystem.Add(filepath.Dir(directory)); err != nil {
		filesystem.Close()
		return nil, err
	}
	if err := filesystem.Add(directory); err != nil {
		filesystem.Close()
		return nil, err
	}
	documentsDirectory := filepath.Join(projectRoot, ".tasking", "documents")
	if err := filesystem.Add(documentsDirectory); err != nil && !errors.Is(err, os.ErrNotExist) {
		filesystem.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	watcher := &Watcher{events: make(chan WatchEvent, 16), cancel: cancel, close: filesystem.Close, done: make(chan struct{})}
	go watcher.run(ctx, filesystem, directory, documentsDirectory, debounce)
	return watcher, nil
}

func (w *Watcher) Events() <-chan WatchEvent { return w.events }

func (w *Watcher) Close() error {
	var err error
	w.once.Do(func() {
		w.cancel()
		err = w.close()
		<-w.done
	})
	return err
}

func (w *Watcher) run(ctx context.Context, filesystem *fsnotify.Watcher, directory, documentsDirectory string, debounce time.Duration) {
	defer close(w.done)
	defer close(w.events)
	pending := map[string]time.Time{}
	var timer *time.Timer
	var timerChannel <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return
		case event, ok := <-filesystem.Events:
			if !ok {
				return
			}
			if (event.Name == directory || event.Name == documentsDirectory) && event.Op&fsnotify.Create != 0 {
				if err := filesystem.Add(event.Name); err == nil {
					w.emitExisting(ctx, event.Name)
				}
				continue
			}
			if filepath.Ext(event.Name) != ".md" || event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
			pending[event.Name] = time.Now().Add(debounce)
			timer, timerChannel = resetTimer(timer, debounce)
		case _, ok := <-filesystem.Errors:
			if !ok {
				return
			}
		case <-timerChannel:
			now := time.Now()
			var next time.Time
			for path, due := range pending {
				if due.After(now) {
					if next.IsZero() || due.Before(next) {
						next = due
					}
					continue
				}
				w.emit(ctx, path)
				delete(pending, path)
			}
			if !next.IsZero() {
				timer, timerChannel = resetTimer(timer, time.Until(next))
			} else {
				timerChannel = nil
			}
		}
	}
}

func (w *Watcher) emitExisting(ctx context.Context, directory string) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".md" {
			w.emit(ctx, filepath.Join(directory, entry.Name()))
		}
	}
}

func (w *Watcher) emit(ctx context.Context, path string) {
	event := WatchEvent{Path: path}
	version, err := FileVersion(path)
	if err != nil {
		event.Err = err
	} else if !version.Exists {
		event.Removed = true
	} else {
		if filepath.Base(filepath.Dir(path)) == "documents" {
			event.Document, event.Err = ReadDocumentFile(path)
		} else {
			event.Entity, event.Err = ReadEntityFile(path)
		}
		event.Version = version
	}
	if errors.Is(event.Err, os.ErrNotExist) {
		event.Removed = true
		event.Err = nil
	}
	select {
	case w.events <- event:
	case <-ctx.Done():
	}
}

func resetTimer(timer *time.Timer, duration time.Duration) (*time.Timer, <-chan time.Time) {
	if timer == nil {
		timer = time.NewTimer(duration)
		return timer, timer.C
	}
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
	timer.Reset(duration)
	return timer, timer.C
}

func IsDocumentWatchEvent(event WatchEvent) bool {
	return event.Document != nil || filepath.Base(filepath.Dir(event.Path)) == "documents"
}

func WatchEventDocumentID(event WatchEvent) domain.DocumentID {
	if event.Document != nil {
		return event.Document.ID
	}
	return domain.DocumentID(strings.TrimSuffix(filepath.Base(event.Path), ".md"))
}

func WatchEventID(event WatchEvent) domain.ID {
	if event.Entity != nil {
		return event.Entity.ID
	}
	return domain.ID(strings.TrimSuffix(filepath.Base(event.Path), ".md"))
}
