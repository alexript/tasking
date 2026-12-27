package logic

import "sync"

// Reloader owns the loaded logic state and rebuilds it on demand: it picks
// up edits made through the editor and external changes to the personal or
// project layer directories without restarting the process.
type Reloader struct {
	options SourcesOptions

	reloadMu sync.Mutex
	mu       sync.RWMutex
	engine   *Engine
	issues   []LoadIssue
	loaded   []LayeredSource
}

// NewReloader returns a Reloader with all layers loaded once.
func NewReloader(options SourcesOptions) *Reloader {
	reloader := &Reloader{options: options}
	reloader.Reload()
	return reloader
}

// Engine returns the engine of the last reload.
func (r *Reloader) Engine() *Engine {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.engine
}

// Issues returns the load issues of the last reload.
func (r *Reloader) Issues() []LoadIssue {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]LoadIssue(nil), r.issues...)
}

// Loaded returns the sources successfully evaluated into the engine by the
// last reload, in load order. Broken sources are absent; their issues are
// reported by Issues.
func (r *Reloader) Loaded() []LayeredSource {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]LayeredSource(nil), r.loaded...)
}

// Reload rebuilds the engine from all layers with the same merging and
// diagnostics rules as the initial load. A clean build replaces the active
// engine atomically. A failed later build keeps the previous engine and
// loaded sources while exposing the new issues. The result reports whether
// the active engine was replaced.
func (r *Reloader) Reload() bool {
	r.reloadMu.Lock()
	defer r.reloadMu.Unlock()
	engine, issues, loaded := loadWithReport(r.options)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.issues = issues
	if len(issues) > 0 && r.engine != nil {
		return false
	}
	r.engine = engine
	r.loaded = loaded
	return true
}
