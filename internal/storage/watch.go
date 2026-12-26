package storage

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/fsnotify/fsnotify"
)

type WatchEvent struct {
	Path           string
	Entity         *domain.Entity
	Document       *domain.Document
	RegressionPlan *domain.RegressionPlan
	RegressionRun  *domain.RegressionRun
	Resource       string
	Version        Version
	Config         bool
	Removed        bool
	Err            error
}

type WatchOptions struct {
	Debounce     time.Duration
	ResourceDirs []string
}

// watchTarget is a debounced watcher entry: a file path to emit or a resource
// directory to rescan when the debounce elapses.
type watchTarget struct {
	due   time.Time
	isDir bool
}

type Watcher struct {
	events       chan WatchEvent
	projectRoot  string
	resourceDirs []string
	cancel       context.CancelFunc
	close        func() error
	done         chan struct{}
	once         sync.Once
}

func WatchProject(parent context.Context, projectRoot string, debounce time.Duration) (*Watcher, error) {
	return WatchProjectOptions(parent, projectRoot, WatchOptions{Debounce: debounce})
}

func WatchProjectOptions(parent context.Context, projectRoot string, options WatchOptions) (*Watcher, error) {
	debounce := options.Debounce
	if debounce <= 0 {
		debounce = 100 * time.Millisecond
	}
	filesystem, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	directory := filepath.Join(projectRoot, ProjectDirName, EntitiesDirName)
	if err := filesystem.Add(filepath.Dir(directory)); err != nil {
		filesystem.Close()
		return nil, err
	}
	if err := filesystem.Add(directory); err != nil {
		filesystem.Close()
		return nil, err
	}
	documentsDirectory := filepath.Join(projectRoot, ProjectDirName, DocumentsDirName)
	if err := filesystem.Add(documentsDirectory); err != nil && !errors.Is(err, os.ErrNotExist) {
		filesystem.Close()
		return nil, err
	}
	resourceDirs := watchResourceDirs(projectRoot, append(append([]string{}, options.ResourceDirs...), ".tasking/regressions/plans", ".tasking/regressions/runs"))
	ctx, cancel := context.WithCancel(parent)
	watcher := &Watcher{events: make(chan WatchEvent, 16), projectRoot: projectRoot, resourceDirs: resourceDirs, cancel: cancel, close: filesystem.Close, done: make(chan struct{})}
	for _, dir := range resourceDirs {
		watcher.addResourceTree(filesystem, dir)
		watcher.watchMissingAncestor(filesystem, dir)
	}
	go watcher.run(ctx, filesystem, directory, documentsDirectory, debounce)
	return watcher, nil
}

func (w *Watcher) Events() <-chan WatchEvent { return w.events }

func (w *Watcher) Close() error {
	var err error
	w.once.Do(func() {
		w.cancel()
		<-w.done
		err = w.close()
	})
	return err
}

func watchResourceDirs(projectRoot string, dirs []string) []string {
	result := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		result = append(result, filepath.Join(projectRoot, filepath.FromSlash(dir)))
	}
	return result
}

func (w *Watcher) addResourceTree(filesystem *fsnotify.Watcher, root string) {
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !entry.IsDir() {
			return nil
		}
		_ = filesystem.Add(path)
		return nil
	})
}

func (w *Watcher) watchMissingAncestor(filesystem *fsnotify.Watcher, dir string) {
	current := dir
	for {
		parent := filepath.Dir(current)
		if parent == current {
			return
		}
		if _, err := os.Stat(parent); err == nil {
			_ = filesystem.Add(parent)
			return
		}
		current = parent
	}
}

func (w *Watcher) inResourceTree(path string) bool {
	for _, dir := range w.resourceDirs {
		if path == dir || strings.HasPrefix(path, dir+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func (w *Watcher) isResourceAncestor(path string) bool {
	for _, dir := range w.resourceDirs {
		if strings.HasPrefix(dir, path+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func (w *Watcher) run(ctx context.Context, filesystem *fsnotify.Watcher, directory, documentsDirectory string, debounce time.Duration) {
	defer close(w.done)
	defer close(w.events)
	pending := map[string]watchTarget{}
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
			if event.Op == fsnotify.Chmod {
				continue
			}
			if w.inResourceTree(event.Name) || w.isResourceAncestor(event.Name) {
				w.handleResourceEvent(ctx, filesystem, event, debounce, &pending, &timer, &timerChannel)
				continue
			}
			if (event.Name == directory || event.Name == documentsDirectory) && event.Op&fsnotify.Create != 0 {
				if err := filesystem.Add(event.Name); err == nil {
					w.emitExisting(ctx, event.Name, false)
				}
				continue
			}
			isConfig := event.Name == filepath.Join(filepath.Dir(directory), ConfigFileName)
			if (!isConfig && filepath.Ext(event.Name) != ".md") || event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
			pending[event.Name] = watchTarget{due: time.Now().Add(debounce)}
			timer, timerChannel = resetTimer(timer, debounce)
		case _, ok := <-filesystem.Errors:
			if !ok {
				return
			}
		case <-timerChannel:
			now := time.Now()
			var next time.Time
			for path, target := range pending {
				if target.due.After(now) {
					if next.IsZero() || target.due.Before(next) {
						next = target.due
					}
					continue
				}
				delete(pending, path)
				if target.isDir {
					w.rescanResourceDir(ctx, filesystem, path)
					continue
				}
				w.emit(ctx, path)
			}
			if !next.IsZero() {
				timer, timerChannel = resetTimer(timer, time.Until(next))
			} else {
				timerChannel = nil
			}
		}
	}
}

func (w *Watcher) handleResourceEvent(ctx context.Context, filesystem *fsnotify.Watcher, event fsnotify.Event, debounce time.Duration, pending *map[string]watchTarget, timer **time.Timer, timerChannel *<-chan time.Time) {
	if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
		if event.Op&(fsnotify.Create|fsnotify.Rename) != 0 {
			_ = filesystem.Add(event.Name)
			if w.inResourceTree(event.Name) {
				w.addResourceTree(filesystem, event.Name)
				w.emitExisting(ctx, event.Name, true)
			} else if w.isResourceAncestor(event.Name) {
				for _, dir := range w.resourceDirs {
					if strings.HasPrefix(dir, event.Name+string(filepath.Separator)) {
						w.addResourceTree(filesystem, dir)
					}
				}
			}
			(*pending)[event.Name] = watchTarget{due: time.Now().Add(debounce), isDir: true}
			*timer, *timerChannel = resetTimer(*timer, debounce)
		}
		return
	}
	if event.Op&(fsnotify.Write|fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 || !w.inResourceTree(event.Name) {
		return
	}
	(*pending)[event.Name] = watchTarget{due: time.Now().Add(debounce)}
	*timer, *timerChannel = resetTimer(*timer, debounce)
}

// rescanResourceDir closes the window between a directory Create event and its
// watch registration: a writer can create subdirectories and files before
// fsnotify starts watching the new directory, losing their events. The
// debounced rescan watches every directory under the root and emits every
// file found there, so late watchers still observe existing content.
func (w *Watcher) rescanResourceDir(ctx context.Context, filesystem *fsnotify.Watcher, dir string) {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return
	}
	_ = filesystem.Add(dir)
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if entry.IsDir() {
			if path != dir {
				_ = filesystem.Add(path)
			}
			return nil
		}
		w.emit(ctx, path)
		return nil
	})
}

func (w *Watcher) emitExisting(ctx context.Context, directory string, allFiles bool) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !allFiles && filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		w.emit(ctx, filepath.Join(directory, entry.Name()))
	}
}

func (w *Watcher) emit(ctx context.Context, path string) {
	if strings.HasPrefix(filepath.Base(path), ".tasking-") && filepath.Ext(path) == ".tmp" {
		return
	}
	event := WatchEvent{Path: path, Config: path == filepath.Join(w.projectRoot, ProjectDirName, ConfigFileName)}
	resource := w.inResourceTree(path)
	if resource {
		if relative, relativeErr := filepath.Rel(w.projectRoot, path); relativeErr == nil {
			event.Resource = filepath.ToSlash(relative)
		}
	}
	version, err := FileVersion(path)
	switch {
	case err != nil:
		event.Err = err
	case !version.Exists:
		event.Removed = true
	default:
		event.Version = version
		if !resource && !event.Config {
			if filepath.Base(filepath.Dir(path)) == DocumentsDirName {
				event.Document, event.Err = ReadDocumentFile(path)
			} else {
				event.Entity, event.Err = ReadEntityFile(path)
			}
		}
	}
	if event.Err == nil && event.Version.Exists {
		if IsRegressionPlanWatchEvent(event) {
			event.RegressionPlan, event.Err = ReadRegressionPlanFile(path)
		} else if IsRegressionRunWatchEvent(event) {
			event.RegressionRun, event.Err = ReadRegressionRunFile(path)
		}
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
	return event.Resource == "" && (event.Document != nil || filepath.Base(filepath.Dir(event.Path)) == DocumentsDirName)
}

func IsResourceWatchEvent(event WatchEvent) bool {
	return event.Resource != ""
}

func IsRegressionPlanWatchEvent(event WatchEvent) bool {
	return event.Resource != "" && (event.RegressionPlan != nil || filepath.Base(filepath.Dir(event.Path)) == PlansDirName)
}

func IsRegressionRunWatchEvent(event WatchEvent) bool {
	return event.Resource != "" && (event.RegressionRun != nil || filepath.Base(filepath.Dir(event.Path)) == RunsDirName)
}

func WatchEventRegressionPlanID(event WatchEvent) domain.RegressionPlanID {
	if event.RegressionPlan != nil {
		return event.RegressionPlan.ID
	}
	return domain.RegressionPlanID(strings.TrimSuffix(filepath.Base(event.Path), ".md"))
}

func WatchEventRegressionRunID(event WatchEvent) domain.RegressionRunID {
	if event.RegressionRun != nil {
		return event.RegressionRun.ID
	}
	return domain.RegressionRunID(strings.TrimSuffix(filepath.Base(event.Path), ".md"))
}

func IsConfigWatchEvent(event WatchEvent) bool {
	return event.Config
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
