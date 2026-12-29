package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

func TestSelectRendersDependenciesAndBlocksFromSelection(t *testing.T) {
	app, task := newTestApp(t)
	missing := domain.ID("TSK-00MISSING000000000000000")
	dangling, err := domain.NewEntity(domain.KindTask, "Dangling task", task.ParentID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	dangling.DependsOn = []domain.ID{missing, task.ID}
	app.Service.ApplyExternal(storage.WatchEvent{Entity: dangling})

	app.Select(dangling.ID)
	dependencies := app.Dependencies.GetText(true)
	if !strings.Contains(dependencies, string(missing)) || !strings.Contains(dependencies, "missing") {
		t.Fatalf("missing dependency is not rendered: %q", dependencies)
	}
	if !strings.Contains(dependencies, string(task.ID)) || !strings.Contains(dependencies, "Task title") {
		t.Fatalf("known dependency is not rendered: %q", dependencies)
	}

	app.Select(task.ID)
	dependencies = app.Dependencies.GetText(true)
	if !strings.Contains(dependencies, string(dangling.ID)) || !strings.Contains(dependencies, "Dangling task") {
		t.Fatalf("blocking entity is not rendered: %q", dependencies)
	}
	if !strings.Contains(app.Details.GetText(true), "Task title") {
		t.Fatalf("details were not rendered: %q", app.Details.GetText(true))
	}
}
