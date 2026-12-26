package tui

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
)

func TestUXTreeControlExposesRenderedNodeText(t *testing.T) {
	app, task := newTestApp(t)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Refresh()
	tree := controlByID(t, app.UXControls(), "main.entities")
	if tree.Role != "tree" {
		t.Fatalf("tree control role = %q", tree.Role)
	}
	if tree.Value != string(task.ID) {
		t.Fatalf("tree value = %q, want selected ID %s", tree.Value, task.ID)
	}
	for _, want := range []string{"Epic title", "Story title", "Task title"} {
		if !strings.Contains(tree.Text, want) {
			t.Fatalf("tree text %q misses %q", tree.Text, want)
		}
	}
}

func TestUXControlsCoverMVPScenarios(t *testing.T) {
	app, task := newTestApp(t)
	app.Layout().SetRect(0, 0, 120, 40)
	assertUniqueControlIDs(t, app.UXControls())
	requireControls(t, app.UXControls(), "main.entities", "main.details", "main.dependencies")

	form := app.ShowCreate(domain.KindTask, task.ParentID)
	form.Form.SetRect(0, 0, 100, 30)
	controls := app.UXControls()
	assertUniqueControlIDs(t, controls)
	requireControls(t, controls,
		"entity-form.kind", "entity-form.title", "entity-form.description", "entity-form.priority", "entity-form.parent",
		"entity-form.save", "entity-form.cancel",
	)
	form.title.SetText("Stable title")
	controls = app.UXControls()
	title := controlByID(t, controls, "entity-form.title")
	if title.Label != "Title: " || title.Value != "Stable title" || title.Role != "input" || !title.Enabled || !title.Visible || title.Bounds.Width == 0 {
		t.Fatalf("title control = %#v", title)
	}
	form.saveButton.SetDisabled(true)
	if save := controlByID(t, app.UXControls(), "entity-form.save"); save.Enabled {
		t.Fatal("disabled Save button reported as enabled")
	}
	if err := app.SetUXControlEnabled("entity-form.title", false); err != nil {
		t.Fatal(err)
	}
	if title := controlByID(t, app.UXControls(), "entity-form.title"); title.Enabled {
		t.Fatal("disabled title input reported as enabled")
	}
	if err := app.SetUXControlEnabled("entity-form.title", true); err != nil {
		t.Fatal(err)
	}
	app.Application.SetFocus(form.title)
	if title := controlByID(t, app.UXControls(), "entity-form.title"); !title.Focused {
		t.Fatal("focused title input lost logical focus")
	}
	for _, id := range []string{"main.entities", "main.details", "main.dependencies"} {
		if controlByID(t, app.UXControls(), id).Visible {
			t.Fatalf("covered main control %s reported visible", id)
		}
	}
	form.cancel()

	search := app.ShowSearch()
	search.Layout.SetRect(0, 0, 120, 40)
	search.Query.SetText("needle")
	controls = app.UXControls()
	assertUniqueControlIDs(t, controls)
	requireControls(t, controls, "search.query", "search.filters", "search.results", "search.preview")
	if query := controlByID(t, controls, "search.query"); query.Value != "needle" || query.Role != "search" {
		t.Fatalf("query control = %#v", query)
	}
	search.Close()

	settings := app.ShowSettings()
	settings.Form.SetRect(0, 0, 120, 40)
	controls = app.UXControls()
	assertUniqueControlIDs(t, controls)
	requireControls(t, controls,
		"settings.scope", "settings.theme", "settings.nerdfont", "settings.scrollbars",
		"settings.search.sort", "settings.search.group", "settings.search.limit", "settings.agents", "settings.keys",
		"settings.reset-key", "settings.sources", "settings.save", "settings.apply-session", "settings.reset", "settings.cancel",
		"settings.default-priority.epic", "settings.default-priority.story", "settings.default-priority.task",
		"settings.default-priority.subtask", "settings.default-priority.bug",
	)
	for _, id := range []string{"settings.keys", "settings.agents"} {
		if control := controlByID(t, controls, id); strings.TrimSpace(control.Label) == "" {
			t.Errorf("control %s has no label", id)
		}
	}
}

func TestUXSettingsButtonsAndSourcesReportVisibility(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	defer settings.Close()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(120, 40)
	settings.Layout.SetRect(0, 0, 120, 40)
	settings.Layout.Draw(screen)

	controls := app.UXControls()
	for _, id := range []string{"settings.save", "settings.apply-session", "settings.reset", "settings.cancel", "settings.sources"} {
		control := controlByID(t, controls, id)
		if !control.Visible {
			t.Errorf("control %s reported invisible: bounds=%+v", id, control.Bounds)
		}
	}
	theme := controlByID(t, controls, "settings.theme")
	for _, want := range []string{"Tasking Default", "Dark", "Light", "Catppuccin Latte", "Catppuccin Mocha"} {
		if !strings.Contains(theme.Text, want) {
			t.Errorf("theme control text %q misses available option %q", theme.Text, want)
		}
	}
}

func TestUXControlsFollowFormModeMembership(t *testing.T) {
	app, task := newTestApp(t)
	app.ShowEdit(task.ID)
	edit := app.UXControls()
	requireControls(t, edit, "entity-form.title", "entity-form.description", "entity-form.priority")
	for _, id := range []string{"entity-form.kind", "entity-form.parent"} {
		if controlExists(edit, id) {
			t.Errorf("edit form contains unattached control %s", id)
		}
	}
	app.activeForm.cancel()
	app.ShowMove(task.ID)
	move := app.UXControls()
	requireControls(t, move, "entity-form.parent")
	for _, id := range []string{"entity-form.kind", "entity-form.title", "entity-form.description", "entity-form.priority"} {
		if controlExists(move, id) {
			t.Errorf("move form contains unattached control %s", id)
		}
	}
}

func TestUXControlIDsSurviveScreenRebuilds(t *testing.T) {
	app, task := newTestApp(t)
	firstForm := app.ShowCreate(domain.KindTask, task.ParentID)
	firstForm.Form.SetRect(0, 0, 100, 30)
	firstForm.kind.SetLabel("Localized kind")
	first := visibleControlIDs(app.UXControls())
	firstForm.cancel()
	secondForm := app.ShowCreate(domain.KindTask, task.ParentID)
	secondForm.Form.SetRect(0, 0, 100, 30)
	second := visibleControlIDs(app.UXControls())
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("form IDs changed\nfirst: %#v\nsecond: %#v", first, second)
	}
	secondForm.cancel()

	search := app.ShowSearch()
	search.Layout.SetRect(0, 0, 120, 40)
	first = visibleControlIDs(app.UXControls())
	search.Close()
	secondSearch := app.ShowSearch()
	secondSearch.Layout.SetRect(0, 0, 120, 40)
	second = visibleControlIDs(app.UXControls())
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("search IDs changed\nfirst: %#v\nsecond: %#v", first, second)
	}
	secondSearch.Close()
	settings := app.ShowSettings()
	settings.Form.SetRect(0, 0, 120, 40)
	first = visibleControlIDs(app.UXControls())
	settings.Close()
	rebuiltSettings := app.ShowSettings()
	rebuiltSettings.Form.SetRect(0, 0, 120, 40)
	second = visibleControlIDs(app.UXControls())
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("settings IDs changed\nfirst: %#v\nsecond: %#v", first, second)
	}
}

func visibleControlIDs(controls []ux.ControlSnapshot) []string {
	ids := []string{}
	for _, control := range controls {
		if control.Visible {
			ids = append(ids, control.ControlID)
		}
	}
	sort.Strings(ids)
	return ids
}

func assertUniqueControlIDs(t *testing.T, controls []ux.ControlSnapshot) {
	t.Helper()

	seen := map[string]struct{}{}
	for _, control := range controls {
		if control.ControlID == "" || control.Role == "" {
			t.Errorf("incomplete control: %#v", control)
		}
		if _, ok := seen[control.ControlID]; ok {
			t.Errorf("duplicate control ID %q", control.ControlID)
		}
		seen[control.ControlID] = struct{}{}
	}
}

func requireControls(t *testing.T, controls []ux.ControlSnapshot, ids ...string) {
	t.Helper()

	for _, id := range ids {
		controlByID(t, controls, id)
	}
}

func controlExists(controls []ux.ControlSnapshot, id string) bool {
	for _, control := range controls {
		if control.ControlID == id {
			return true
		}
	}
	return false
}

func controlByID(t *testing.T, controls []ux.ControlSnapshot, id string) ux.ControlSnapshot {
	t.Helper()

	for _, control := range controls {
		if control.ControlID == id {
			return control
		}
	}
	t.Fatalf("control %q not found", id)
	return ux.ControlSnapshot{}
}
