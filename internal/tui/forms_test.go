package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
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
	if entity.Title != "Edited task" || entity.Description != "Edited body\n" || entity.Priority != 7 {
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
	if label := move.Form.GetFormItem(0).GetLabel(); label != "Parent: ▼" {
		t.Fatalf("move field = %q", label)
	}
	move.cancel()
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
