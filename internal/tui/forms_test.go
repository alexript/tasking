package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestCreateEditMoveAndCancelForms(t *testing.T) {
	app, task := newTestApp(t)
	epicNode := app.Service.Tree("")[0]
	storyNode := epicNode.Children[0]
	before := len(app.Service.Entities())
	created := app.ShowCreate(domain.KindStory, epicNode.Entity.ID)
	created.title.SetText("Created story")
	created.description.SetText("Created body", true)
	created.priority.SetText("15")
	if err := created.save(); err != nil {
		t.Fatal(err)
	}
	if len(app.Service.Entities()) != before+1 || app.activeForm != nil {
		t.Fatal("create form did not save and close")
	}

	cancelled := app.ShowCreate(domain.KindTask, storyNode.Entity.ID)
	cancelled.title.SetText("Discarded")
	cancelled.cancel()
	if len(app.Service.Entities()) != before+1 {
		t.Fatal("cancel wrote an entity")
	}

	edited := app.ShowEdit(task.ID)
	edited.title.SetText("Edited task")
	edited.description.SetText("Edited body", true)
	edited.priority.SetText("7")
	if err := edited.save(); err != nil {
		t.Fatal(err)
	}
	entity, _ := app.Service.Get(task.ID)
	if entity.Title != "Edited task" || entity.Description != "Edited body" || entity.Priority != 7 {
		t.Fatalf("edited entity = %#v", entity)
	}

	secondStory, err := app.Service.Create(t.Context(), service.CreateInput{
		Kind: domain.KindStory, Title: "Second story", ParentID: epicNode.Entity.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	moved := app.ShowMove(task.ID)
	selectParent(t, moved, secondStory.ID)
	if err := moved.save(); err != nil {
		t.Fatal(err)
	}
	entity, _ = app.Service.Get(task.ID)
	if entity.ParentID != secondStory.ID {
		t.Fatalf("parent = %s", entity.ParentID)
	}
}

func TestFormValidationAndConflict(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowEdit(task.ID)
	form.priority.SetText("invalid")
	if err := form.save(); err == nil {
		t.Fatal("invalid priority accepted")
	}
	form.priority.SetText("1")
	form.title.SetText(" ")
	if err := form.save(); err == nil {
		t.Fatal("empty title accepted")
	}
	form.cancel()

	conflicted := app.ShowEdit(task.ID)
	title := "External update"
	if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	conflicted.title.SetText("Local update")
	if err := conflicted.save(); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("conflict error = %v", err)
	}
	if app.activeForm == nil || !strings.Contains(app.Status.GetText(true), "conflict") {
		t.Fatal("conflict did not keep form open with an error")
	}
	conflicted.cancel()
	entity, _ := app.Service.Get(task.ID)
	if entity.Title != "External update" {
		t.Fatalf("external value was overwritten: %q", entity.Title)
	}
}

func TestParentDropdownExcludesDoneParents(t *testing.T) {
	app, task := newTestApp(t)
	epicNode := app.Service.Tree("")[0]
	storyNode := epicNode.Children[0]
	doneStory, err := app.Service.Create(t.Context(), service.CreateInput{
		Kind: domain.KindStory, Title: "Done story", ParentID: epicNode.Entity.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	doneChild, err := app.Service.Create(t.Context(), service.CreateInput{
		Kind: domain.KindTask, Title: "Done child", ParentID: doneStory.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Service.Complete(t.Context(), doneChild.ID); err != nil {
		t.Fatal(err)
	}

	move := app.ShowMove(task.ID)
	assertParentAbsent(t, move, doneStory.ID)
	if len(move.parentIDs) == 0 || move.parentIDs[0] != storyNode.Entity.ID {
		t.Fatalf("open parent missing from dropdown %#v", move.parentIDs)
	}
	move.cancel()

	create := app.ShowCreate(domain.KindTask, storyNode.Entity.ID)
	assertParentAbsent(t, create, doneStory.ID)
	create.cancel()

	// The done story stays listed as the current parent of its child so the
	// move form keeps its current selection.
	moveChild := app.ShowMove(doneChild.ID)
	assertParentPresent(t, moveChild, doneStory.ID)
	moveChild.cancel()
}

func TestMoveFormDetectsExternalConflict(t *testing.T) {
	app, task := newTestApp(t)
	epicID := app.Service.Tree(task.ID)[0].Entity.ParentID
	epicID = app.Service.Tree(epicID)[0].Entity.ParentID
	secondStory, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Second story", ParentID: epicID})
	if err != nil {
		t.Fatal(err)
	}
	form := app.ShowMove(task.ID)
	selectParent(t, form, secondStory.ID)
	title := "External update"
	if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Title: &title}); err != nil {
		t.Fatal(err)
	}
	if err := form.save(); !errors.Is(err, storage.ErrVersionConflict) {
		t.Fatalf("move conflict error = %v", err)
	}
	entity, _ := app.Service.Get(task.ID)
	if entity.ParentID == secondStory.ID || app.activeForm == nil {
		t.Fatal("conflicting move changed the entity or closed the form")
	}
	form.cancel()
}

func TestFormsShowOnlyApplicableFields(t *testing.T) {
	app, task := newTestApp(t)
	create := app.ShowCreate(domain.KindTask, task.ParentID)
	if got := create.Form.GetFormItemCount(); got != 5 {
		t.Fatalf("create fields = %d", got)
	}
	create.cancel()
	edit := app.ShowEdit(task.ID)
	if got := edit.Form.GetFormItemCount(); got != 3 {
		t.Fatalf("edit fields = %d", got)
	}
	edit.cancel()
	move := app.ShowMove(task.ID)
	if got := move.Form.GetFormItemCount(); got != 1 {
		t.Fatalf("move fields = %d", got)
	}
	if label := move.Form.GetFormItem(0).GetLabel(); label != "Parent:" {
		t.Fatalf("move field = %q", label)
	}
	move.cancel()

	for _, kind := range []domain.Kind{domain.KindSubtask, domain.KindBug} {
		leaf, err := app.Service.Create(t.Context(), service.CreateInput{Kind: kind, Title: string(kind), ParentID: task.ID})
		if err != nil {
			t.Fatal(err)
		}
		editLeaf := app.ShowEdit(leaf.ID)
		if got := editLeaf.Form.GetFormItemCount(); got != 4 {
			t.Fatalf("%s edit fields = %d", kind, got)
		}
		if label := strings.TrimSpace(editLeaf.result.GetLabel()); label != "Result:" {
			t.Fatalf("%s result label = %q", kind, label)
		}
		editLeaf.result.SetText("Completed through the form")
		requireControls(t, app.UXControls(), "entity-form.result")
		if err := editLeaf.save(); err != nil {
			t.Fatal(err)
		}
		loaded, _ := app.Service.Get(leaf.ID)
		if loaded.Result != "Completed through the form" {
			t.Fatalf("%s result = %q", kind, loaded.Result)
		}
	}
}

func TestCreateFormReportsInvalidConfiguredPriority(t *testing.T) {
	app, task := newTestApp(t)
	app.Config.Values["default_priority"] = map[string]any{"task": "banana"}
	form := app.ShowCreate(domain.KindTask, task.ParentID)
	defer form.cancel()
	if form.priority.GetText() != "" || !strings.Contains(app.Status.GetText(true), "must be an integer") {
		t.Fatalf("priority = %q, status = %q", form.priority.GetText(), app.Status.GetText(true))
	}
}

func TestEntityFormDescriptionResizesWithAvailableHeight(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowEdit(task.ID)
	defer form.cancel()
	longDescription := strings.Repeat("Markdown line\n", 100)
	form.description.SetText(longDescription, true)
	app.Application.SetFocus(form.description)
	cursor := func() [4]int {
		fromRow, fromColumn, toRow, toColumn := form.description.GetCursor()
		return [4]int{fromRow, fromColumn, toRow, toColumn}
	}
	initialCursor := cursor()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	for _, test := range []struct {
		width, height int
		wantRows      int
	}{{width: 120, height: 40, wantRows: 30}, {width: 80, height: 24, wantRows: 14}} {
		screen.SetSize(test.width, test.height)
		form.Form.SetRect(0, 0, test.width, test.height)
		form.Form.Draw(screen)
		screen.Show()
		_, _, _, descriptionHeight := form.description.GetRect()
		if descriptionHeight != test.wantRows || form.description.GetFieldHeight() != test.wantRows {
			t.Fatalf("%dx%d Description height = %d/%d, want %d", test.width, test.height, descriptionHeight, form.description.GetFieldHeight(), test.wantRows)
		}
		if form.description.GetText() != longDescription || cursor() != initialCursor || !form.description.HasFocus() {
			t.Fatal("resize changed Description text, cursor, or focus")
		}
		for _, primitive := range []tview.Primitive{form.title, form.description, form.priority, form.saveButton, form.cancelButton} {
			x, y, width, height := primitive.GetRect()
			if x < 0 || y < 0 || width <= 0 || height <= 0 || x+width > test.width || y+height > test.height {
				t.Fatalf("%dx%d control rect = (%d,%d,%d,%d)", test.width, test.height, x, y, width, height)
			}
		}
		_, descriptionY, _, _ := form.description.GetRect()
		_, priorityY, _, _ := form.priority.GetRect()
		_, saveY, _, _ := form.saveButton.GetRect()
		if descriptionY+descriptionHeight > priorityY || priorityY >= saveY {
			t.Fatal("Description overlaps Priority or buttons")
		}
	}
}

func TestEntityDescriptionOpensAtStartWithResponsiveScrollbar(t *testing.T) {
	for _, size := range []struct {
		width, height int
	}{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, task := newTestApp(t)
			lines := []string{"FIRST LINE"}
			for index := 0; index < 100; index++ {
				lines = append(lines, strings.Repeat("wrapped words ", 8)+"line")
			}
			lines = append(lines, "LAST LINE")
			description := strings.Join(lines, "\n")
			if err := app.Service.Update(t.Context(), task.ID, service.UpdateInput{Description: &description}); err != nil {
				t.Fatal(err)
			}
			form := app.ShowEdit(task.ID)
			app.Application.SetFocus(form.description)
			simulation := newDrawnSimulation(t, app, size.width, size.height)
			fromRow, fromColumn, toRow, toColumn := form.description.GetCursor()
			if fromRow != 0 || fromColumn != 0 || toRow != 0 || toColumn != 0 {
				t.Fatalf("initial cursor = %d/%d/%d/%d, want start", fromRow, fromColumn, toRow, toColumn)
			}
			if offset, _ := form.description.GetOffset(); offset != 0 {
				t.Fatalf("initial row offset = %d, want 0", offset)
			}
			content := simulationText(simulation, size.width, size.height)
			if !strings.Contains(content, "FIRST LINE") || strings.Contains(content, "LAST LINE") {
				t.Fatalf("initial description does not show exactly the beginning:\n%s", content)
			}
			thumbOffset, thumbHeight, visible := form.description.verticalScrollbar()
			if !visible || thumbOffset != 0 || thumbHeight <= 0 {
				t.Fatalf("initial scrollbar = %d/%d/%v", thumbOffset, thumbHeight, visible)
			}
			x, y, width, _ := form.description.textViewport()
			if char, _, _, _ := simulation.GetContent(x+width-1, y); char != '┃' {
				t.Fatalf("initial scrollbar rune = %q, want ┃", char)
			}

			for range 10 {
				pressKey(t, form.description, tcell.KeyPgDn, 0)
			}
			simulation = newDrawnSimulation(t, app, size.width, size.height)
			rowOffset, _ := form.description.GetOffset()
			scrolledThumb, _, visible := form.description.verticalScrollbar()
			if rowOffset == 0 || !visible || scrolledThumb == 0 {
				t.Fatalf("scrollbar after cursor at end: row=%d thumb=%d visible=%v", rowOffset, scrolledThumb, visible)
			}
			if char, _, _, _ := simulation.GetContent(x+width-1, y+scrolledThumb); char != '┃' {
				t.Fatalf("scrolled scrollbar rune = %q, want ┃", char)
			}

			app.Config.Values["scrollbars"] = false
			newDrawnSimulation(t, app, size.width, size.height)
			if _, _, visible := form.description.verticalScrollbar(); visible {
				t.Fatal("scrollbar is visible with scrollbars=false")
			}

			app.Config.Values["scrollbars"] = true
			form.description.SetText("short", false)
			newDrawnSimulation(t, app, size.width, size.height)
			if _, _, visible := form.description.verticalScrollbar(); visible {
				t.Fatal("short description has a scrollbar")
			}
		})
	}
}

func TestScrollableTextAreaUXControlValue(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowEdit(task.ID)
	defer form.close()
	form.description.SetText("description value", false)
	control := formItemUXControl("entity.description", "input", form.description)
	if control.id != "entity.description" || control.value() != "description value" {
		t.Fatalf("UX control = %q/%q", control.id, control.value())
	}
}

func TestParentDropdownOrderDeterministicByContent(t *testing.T) {
	app, task := newTestApp(t)
	storyID := app.Service.Tree(task.ID)[0].Entity.ParentID
	epicID := app.Service.Tree(storyID)[0].Entity.ParentID
	// Create in an order that differs from any content-based ordering.
	low, high := int64(30), int64(10)
	if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Zebra story", ParentID: epicID, Priority: &low}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Alpha story", ParentID: epicID, Priority: &high}); err != nil {
		t.Fatal(err)
	}
	move := app.ShowMove(task.ID)
	defer move.cancel()
	if len(move.parentIDs) < 3 {
		t.Fatalf("parent dropdown = %#v", move.parentIDs)
	}
	entities := app.Service.Entities()
	for i := 1; i < len(move.parentIDs); i++ {
		prev, next := entities[move.parentIDs[i-1]], entities[move.parentIDs[i]]
		if kindIndex(prev.Kind) > kindIndex(next.Kind) ||
			(prev.Kind == next.Kind && prev.Title > next.Title) ||
			(prev.Kind == next.Kind && prev.Title == next.Title && prev.Priority > next.Priority) {
			t.Fatalf("parent dropdown not content-ordered at %d: %s %q after %s %q", i, next.Kind, next.Title, prev.Kind, prev.Title)
		}
	}
	if entities[move.parentIDs[0]].Title != "Alpha story" {
		t.Fatalf("first option = %q, want Alpha story", entities[move.parentIDs[0]].Title)
	}
	if last := entities[move.parentIDs[len(move.parentIDs)-1]]; last.Kind != domain.KindStory || last.Title != "Zebra story" {
		t.Fatalf("last option = %s %q, want story Zebra story", last.Kind, last.Title)
	}
}

func selectParent(t *testing.T, form *EntityForm, id domain.ID) {
	t.Helper()
	for index, candidate := range form.parentIDs {
		if candidate == id {
			form.parent.SetCurrentOption(index)
			return
		}
	}
	t.Fatalf("parent %s not found in %#v", id, form.parentIDs)
}

func assertParentAbsent(t *testing.T, form *EntityForm, id domain.ID) {
	t.Helper()
	for _, candidate := range form.parentIDs {
		if candidate == id {
			t.Fatalf("parent %s listed in dropdown %#v", id, form.parentIDs)
		}
	}
}

func assertParentPresent(t *testing.T, form *EntityForm, id domain.ID) {
	t.Helper()
	for _, candidate := range form.parentIDs {
		if candidate == id {
			return
		}
	}
	t.Fatalf("parent %s missing from dropdown %#v", id, form.parentIDs)
}
