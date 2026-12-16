package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
)

func TestSearchScreenFiltersNavigationAndPreview(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	priority := int64(0)
	second, err := app.Service.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Needle other", ParentID: storyID, Priority: &priority,
	})
	if err != nil {
		t.Fatal(err)
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	app.Application.SetScreen(screen)
	search := app.ShowSearch()
	search.Query.SetText("Needle")
	search.Refresh()
	if len(search.result.Results) != 1 || search.result.Results[0].Entity.ID != second.ID {
		t.Fatalf("search results = %#v", search.result.Results)
	}
	if highlighted := highlightTitle(search.result.Results[0], tcell.ColorYellow); !strings.Contains(highlighted, "["+theme.ColorTag(tcell.ColorYellow)+"]") {
		t.Fatalf("highlighted title = %q", highlighted)
	}
	search.kind.SetCurrentOption(5)
	search.Refresh()
	if len(search.result.Results) != 0 {
		t.Fatal("kind filter did not apply")
	}
	search.kind.SetCurrentOption(0)
	search.Query.SetText("")
	search.parent.SetText(string(storyID))
	search.group.SetCurrentOption(2)
	search.sort.SetCurrentOption(1)
	search.Refresh()
	if len(search.result.Results) != 2 || len(search.rowResults) != 2 {
		t.Fatalf("filtered results = %#v, rows = %#v", search.result.Results, search.rowResults)
	}
	for row := range search.rowResults {
		search.Results.Select(row, 0)
		search.preview(row)
		if strings.Contains(search.Preview.GetText(true), "Needle other") {
			search.OpenRow(row)
			break
		}
	}
	if app.selected != second.ID {
		t.Fatalf("selected after open = %s", app.selected)
	}
}

func TestSearchScreenPrioritySortAndDeletedFilter(t *testing.T) {
	app, task := newTestApp(t)
	if err := app.Service.Delete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	search := app.ShowSearch()
	if len(search.result.Results) != 2 {
		t.Fatalf("visible results = %d", len(search.result.Results))
	}
	search.includeDeleted.SetChecked(true)
	search.state.SetCurrentOption(5)
	search.Refresh()
	if len(search.result.Results) != 1 || search.result.Results[0].Entity.ID != task.ID {
		t.Fatalf("deleted results = %#v", search.result.Results)
	}
	search.Close()
}
