package tui

import (
	"sync"
	"testing"

	"github.com/alexript/tasking/internal/state"
)

func TestAppSessionConcurrentAccessHasNoDataRace(t *testing.T) {
	app, _ := newTestApp(t)
	app.saveSessionState = func(string, state.Session) error { return nil }
	app.updateSession(func(s *state.Session) { s.Expanded = []string{"branch-a"} })

	var wg sync.WaitGroup
	for worker := 0; worker < 6; worker++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				switch id % 3 {
				case 0:
					app.updateSession(func(s *state.Session) {
						s.TreeProportion = 1 + (i % 5)
						s.DependencyProportion = 1 + (i % 7)
					})
					app.rememberSelection()
				case 1:
					_ = app.isExpandedID("branch-a")
					app.setBranchExpandedID("branch-b", nil, i%2 == 0)
					_ = app.sessionSnapshot()
				case 2:
					app.flushSession()
				}
			}
		}(worker)
	}
	wg.Wait()

	snap := app.sessionSnapshot()
	if snap.TreeProportion < 1 || snap.TreeProportion > 5 {
		t.Fatalf("TreeProportion = %d, want within [1,5]", snap.TreeProportion)
	}
	if snap.DependencyProportion < 1 || snap.DependencyProportion > 7 {
		t.Fatalf("DependencyProportion = %d, want within [1,7]", snap.DependencyProportion)
	}
}
