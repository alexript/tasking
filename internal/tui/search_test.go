package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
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

func TestSearchGroupHeaderRendersLabelAndSelectsFirstResult(t *testing.T) {
	app, _ := newTestApp(t)
	screen := app.ShowSearch()
	defer screen.Close()
	if preview := screen.Preview.GetText(true); preview == "" {
		t.Fatal("initial preview is empty")
	}
	assertHeader := func(want string) {
		t.Helper()
		header := screen.Results.GetCell(1, 0)
		if header.Text != tview.Escape(want) {
			t.Fatalf("group header cell = %q, want %q", header.Text, tview.Escape(want))
		}
		if !header.NotSelectable {
			t.Fatal("group header cell is selectable")
		}
		if _, ok := screen.rowResults[1]; ok {
			t.Fatal("group header row mapped to a result")
		}
	}
	firstResultRow := func() int {
		t.Helper()
		first := -1
		for row := range screen.rowResults {
			if first == -1 || row < first {
				first = row
			}
		}
		if first == -1 {
			t.Fatal("no result rows")
		}
		return first
	}
	assertFirstResultSelected := func() {
		t.Helper()
		if row, _ := screen.Results.GetSelection(); row != firstResultRow() {
			t.Fatalf("selected row = %d, want first result row %d", row, firstResultRow())
		}
		if preview := screen.Preview.GetText(true); preview == "" {
			t.Fatal("preview empty after grouping")
		}
	}

	screen.group.SetCurrentOption(2) // kind
	assertHeader("[" + kindLabel(domain.Kind(screen.result.Groups[0].Key)) + "]")
	assertFirstResultSelected()

	screen.group.SetCurrentOption(1) // parent
	entities := app.Service.Entities()
	want := screen.result.Groups[0].Key
	if entity, ok := entities[domain.ID(want)]; ok {
		want = entity.Title
	}
	assertHeader("[" + want + "]")
	assertFirstResultSelected()
}

func TestSearchHighlightsIDAndDescription(t *testing.T) {
	app, task := newTestApp(t)
	description := "Contains Needle in Markdown"
	if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Description: &description}); err != nil {
		t.Fatal(err)
	}
	screen := app.ShowSearch()
	defer screen.Close()
	tag := "[" + theme.ColorTag(tcell.ColorYellow) + "]"
	screen.Query.SetText("Needle")
	if preview := screen.Preview.GetText(false); !strings.Contains(preview, tag+"N") {
		t.Fatalf("description preview = %q", preview)
	}
	screen.Query.SetText(string(task.ID))
	if cell := screen.Results.GetCell(1, 4); !strings.Contains(cell.Text, tag+"T") {
		t.Fatalf("ID cell = %q", cell.Text)
	}
}

func TestSearchScreenUsesConfiguredPreferences(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Another", ParentID: storyID}); err != nil {
		t.Fatal(err)
	}
	app.Config.Values["search"] = map[string]any{"sort": "title", "group": "kind", "limit": 1}
	screen := app.ShowSearch()
	defer screen.Close()
	_, sortOption := screen.sort.GetCurrentOption()
	_, groupOption := screen.group.GetCurrentOption()
	if sortOption != "title" || groupOption != "kind" || len(screen.result.Results) != 1 || len(screen.result.Groups) != 1 {
		t.Fatalf("configured search = sort %q, group %q, result %#v", sortOption, groupOption, screen.result)
	}
}

func TestSearchScreenLimitFilter(t *testing.T) {
	app, _ := newTestApp(t)
	search := app.ShowSearch()
	defer search.Close()
	total := len(search.result.Results)
	if total < 2 {
		t.Fatalf("fixture has %d entities, want at least 2", total)
	}
	search.limit.SetText("1")
	search.Refresh()
	if len(search.result.Results) != 1 {
		t.Fatalf("limited results = %d, want 1", len(search.result.Results))
	}
	search.limit.SetText("-1")
	search.Refresh()
	if len(search.rowResults) != 0 || search.Preview.GetText(true) == "" {
		t.Fatalf("negative limit: rows = %d, preview = %q", len(search.rowResults), search.Preview.GetText(true))
	}
	search.limit.SetText("abc")
	search.Refresh()
	if len(search.rowResults) != 0 {
		t.Fatal("non-numeric limit did not clear results")
	}
	search.limit.SetText("")
	search.Refresh()
	if len(search.result.Results) != total {
		t.Fatalf("cleared limit results = %d, want %d", len(search.result.Results), total)
	}
}

func TestSearchScreenDateFiltersAndInvalidInput(t *testing.T) {
	app, task := newTestApp(t)
	search := app.ShowSearch()
	search.kind.SetCurrentOption(3)
	createdAt := task.CreatedAt.Format(time.RFC3339Nano)
	search.createdFrom.SetText(createdAt)
	search.createdTo.SetText(createdAt)
	search.Refresh()
	if len(search.result.Results) != 1 || search.result.Results[0].Entity.ID != task.ID {
		t.Fatalf("created results = %#v", search.result.Results)
	}
	search.createdFrom.SetText("")
	search.createdTo.SetText("")
	updatedAt := task.UpdatedAt.Format(time.RFC3339Nano)
	search.updatedFrom.SetText(updatedAt)
	search.updatedTo.SetText(updatedAt)
	search.Refresh()
	if len(search.result.Results) != 1 || search.result.Results[0].Entity.ID != task.ID {
		t.Fatalf("updated results = %#v", search.result.Results)
	}
	search.updatedFrom.SetText("")
	search.updatedTo.SetText("")
	search.completedFrom.SetText(createdAt)
	search.Refresh()
	if len(search.result.Results) != 0 {
		t.Fatal("entity without completed_at matched completed filter")
	}
	if err := app.Service.Complete(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	completed, err := app.Service.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	completedAt := completed.CompletedAt.Format(time.RFC3339Nano)
	search.completedFrom.SetText(completedAt)
	search.completedTo.SetText(completedAt)
	search.Refresh()
	if len(search.result.Results) != 1 || search.result.Results[0].Entity.ID != task.ID {
		t.Fatalf("completed results = %#v", search.result.Results)
	}
	search.completedTo.SetText("invalid")
	search.Refresh()
	if len(search.result.Results) != 0 || !strings.Contains(search.Preview.GetText(true), "RFC3339") {
		t.Fatalf("invalid date feedback = %q", search.Preview.GetText(true))
	}

	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(180, 45)
	search.Layout.SetRect(0, 0, 180, 45)
	search.Layout.Draw(simulation)
	simulation.Show()
	content := simulationText(simulation, 180, 45)
	for _, label := range []string{"Created from", "Updated to", "Completed from"} {
		if !strings.Contains(content, label) {
			t.Fatalf("date filter %q is not visible:\n%s", label, content)
		}
	}
	search.Close()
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

func TestSearchScreenHasChildrenFilter(t *testing.T) {
	app, task := newTestApp(t)
	search := app.ShowSearch()
	if len(search.result.Results) != 3 {
		t.Fatalf("default results = %d", len(search.result.Results))
	}
	search.hasChildren.SetCurrentOption(2)
	search.Refresh()
	if len(search.result.Results) != 1 || search.result.Results[0].Entity.ID != task.ID {
		t.Fatalf("leaf results = %#v", search.result.Results)
	}
	search.hasChildren.SetCurrentOption(1)
	search.Refresh()
	if len(search.result.Results) != 2 {
		t.Fatalf("parent results = %#v", search.result.Results)
	}
	search.hasChildren.SetCurrentOption(0)
	search.Refresh()
	if len(search.result.Results) != 3 {
		t.Fatalf("reset results = %d", len(search.result.Results))
	}
	search.Close()
}

func TestSearchEnterFromQueryOpensTopResult(t *testing.T) {
	app, task := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(120, 40)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer func() {
		app.Application.Stop()
		select {
		case <-runDone:
		case <-time.After(3 * time.Second):
		}
		screen.Fini()
	}()
	focused := func() tview.Primitive {
		result := make(chan tview.Primitive, 1)
		app.Application.QueueUpdateDraw(func() { result <- app.Application.GetFocus() })
		return <-result
	}
	within := func(check func() bool, message string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			if check() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal(message)
	}
	waitFocus := func(wanted tview.Primitive) {
		t.Helper()
		within(func() bool { return baseFormPrimitive(focused()) == wanted }, fmt.Sprintf("focus did not reach %T", wanted))
	}
	screen.InjectKey(tcell.KeyRune, '/', tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeSearch != nil }) }, "search did not open")
	search := uiValue(app, func() *SearchScreen { return app.activeSearch })
	waitFocus(search.Query)
	// Query with a letter outside Crockford base32 (i, l, o, u) so it can
	// never fuzzy-match an entity ID: ULIDs are uppercase base32, and the
	// matcher is case-insensitive, so any plain-word query occasionally
	// matches a freshly generated ID and yields extra results.
	for _, r := range "ask ti" {
		screen.InjectKey(tcell.KeyRune, r, tcell.ModNone)
	}
	count := -1
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		app.Application.QueueUpdateDraw(func() { count = len(search.result.Results) })
		if count == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if count != 1 {
		query := uiValue(app, func() string { return search.Query.GetText() })
		t.Fatalf("query did not reduce results to the task: query=%q count=%d", query, count)
	}
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	within(func() bool {
		selected := ""
		closed := false
		app.Application.QueueUpdateDraw(func() { selected = string(app.selected); closed = app.activeSearch == nil })
		return closed && selected == string(task.ID)
	}, "Enter from query did not open the top result in the main tree")

	screen.InjectKey(tcell.KeyRune, '/', tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeSearch != nil }) }, "search did not reopen")
	search = uiValue(app, func() *SearchScreen { return app.activeSearch })
	waitFocus(search.Query)
	for _, r := range "unmatched-query" {
		screen.InjectKey(tcell.KeyRune, r, tcell.ModNone)
	}
	within(func() bool {
		count := -1
		app.Application.QueueUpdateDraw(func() { count = len(search.rowResults) })
		return count == 0
	}, "query did not empty the result list")
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFocus(search.kind)
}

func TestSearchKeyboardNavigationRealEventLoop(t *testing.T) {
	app, task := newTestApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	screen.SetSize(120, 40)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer func() {
		app.Application.Stop()
		select {
		case <-runDone:
		case <-time.After(3 * time.Second):
		}
		screen.Fini()
	}()
	focused := func() tview.Primitive {
		result := make(chan tview.Primitive, 1)
		app.Application.QueueUpdateDraw(func() { result <- app.Application.GetFocus() })
		return <-result
	}
	within := func(check func() bool, message string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			if check() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal(message)
	}
	waitFocus := func(wanted tview.Primitive) {
		t.Helper()
		within(func() bool { return baseFormPrimitive(focused()) == wanted }, fmt.Sprintf("focus did not reach %T", wanted))
	}
	screen.InjectKey(tcell.KeyRune, '/', tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeSearch != nil }) }, "search did not open")
	search := uiValue(app, func() *SearchScreen { return app.activeSearch })
	waitFocus(search.Query)
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	waitFocus(search.kind)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	for range 3 {
		screen.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
	}
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	waitFocus(search.kind)
	within(func() bool {
		count := 0
		app.Application.QueueUpdateDraw(func() { count = len(search.result.Results) })
		return count == 1
	}, "kind filter did not reduce results to the task")
	for _, item := range []tview.FormItem{
		search.state, search.hasChildren, search.parent, search.minPriority, search.maxPriority,
		search.createdFrom, search.createdTo, search.updatedFrom, search.updatedTo,
		search.completedFrom, search.completedTo, search.group, search.sort, search.descending, search.includeDeleted, search.limit,
	} {
		screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
		waitFocus(item)
	}
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	waitFocus(search.Results)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	within(func() bool {
		selected := ""
		closed := false
		app.Application.QueueUpdateDraw(func() { selected = string(app.selected); closed = app.activeSearch == nil })
		return closed && selected == string(task.ID)
	}, "Enter did not open the filtered result")

	screen.InjectKey(tcell.KeyRune, '/', tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeSearch != nil }) }, "search did not reopen")
	search = uiValue(app, func() *SearchScreen { return app.activeSearch })
	waitFocus(search.Query)
	screen.InjectKey(tcell.KeyBacktab, 0, tcell.ModNone)
	waitFocus(search.Results)
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	waitFocus(search.Query)
	screen.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
	waitFocus(search.kind)
	screen.InjectKey(tcell.KeyBacktab, 0, tcell.ModNone)
	waitFocus(search.Query)
	screen.InjectKey(tcell.KeyEscape, 0, tcell.ModNone)
	within(func() bool { return uiValue(app, func() bool { return app.activeSearch == nil }) }, "Esc did not close search")
}
