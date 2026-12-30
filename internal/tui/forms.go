package tui

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	ActionCreate ActionID = "entity.create"
	ActionEdit   ActionID = "entity.edit"
	ActionMove   ActionID = "entity.move"
)

type formMode int

const (
	formCreate formMode = iota
	formEdit
	formMove
)

type entityFormView struct {
	*focusedForm
	description *scrollableTextArea
}

func (f *entityFormView) Draw(screen tcell.Screen) {
	f.resizeDescription()
	f.focusedForm.Draw(screen)
}

func (f *entityFormView) resizeDescription() {
	if f.description == nil {
		return
	}
	_, _, _, available := f.GetInnerRect()
	containsDescription := false
	for index := 0; index < f.GetFormItemCount(); index++ {
		item := f.GetFormItem(index)
		if item == f.description {
			containsDescription = true
			available--
			continue
		}
		itemHeight := item.GetFieldHeight()
		if itemHeight <= 0 {
			itemHeight = tview.DefaultFormFieldHeight
		}
		available -= itemHeight + 1
	}
	if !containsDescription {
		return
	}
	if f.GetButtonCount() > 0 {
		available--
	}
	if available < 3 {
		available = 3
	}
	f.description.SetSize(available, 0)
}

type EntityForm struct {
	app          *App
	Form         *entityFormView
	kind         *tview.DropDown
	title        *tview.InputField
	description  *scrollableTextArea
	priority     *tview.InputField
	result       *tview.InputField
	parent       *tview.DropDown
	saveButton   *tview.Button
	cancelButton *tview.Button
	mode         formMode
	entityID     domain.ID
	parentID     domain.ID
	parentIDs    []domain.ID
	version      storage.Version
}

func (a *App) registerFormActions() {
	actions := []Action{
		{ID: ActionCreate, Label: l10n.Tr("action.create"), Keys: []KeyBinding{{Key: tcell.KeyInsert}}, Run: func() {
			kind, parent := domain.KindEpic, domain.ID("")
			if entity, err := a.Service.Get(a.selected); err == nil {
				parent = entity.ID
				switch entity.Kind {
				case domain.KindEpic:
					kind = domain.KindStory
				case domain.KindStory:
					kind = domain.KindTask
				case domain.KindTask:
					kind = domain.KindSubtask
				default:
					kind, parent = domain.KindEpic, ""
				}
			}
			a.ShowCreate(kind, parent)
		}},
		{ID: ActionEdit, Label: l10n.Tr("action.edit"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Run: func() {
			if a.selected != "" {
				a.ShowEdit(a.selected)
			}
		}},
		{ID: ActionMove, Label: l10n.Tr("action.move"), Keys: []KeyBinding{runeBinding('m')}, Run: func() {
			if a.selected != "" {
				a.ShowMove(a.selected)
			}
		}},
	}
	for _, action := range actions {
		if err := a.Actions.Register(action); err != nil {
			panic(err)
		}
	}
}

func (a *App) ShowCreate(kind domain.Kind, parentID domain.ID) *EntityForm {
	form := newEntityForm(a, formCreate)
	form.kind.SetCurrentOption(kindIndex(kind))
	form.setDefaultPriority()
	form.parentID = parentID
	form.updateParents()
	form.show(l10n.Tr("tui.create_entity"))
	return form
}

func (a *App) ShowEdit(id domain.ID) *EntityForm {
	entity, err := a.Service.Get(id)
	if err != nil {
		a.setError(err)
		return nil
	}
	form := newEntityForm(a, formEdit)
	form.entityID = id
	form.version, _ = a.Service.Version(id)
	form.kind.SetCurrentOption(kindIndex(entity.Kind))
	form.title.SetText(entity.Title)
	form.description.SetText(entity.Description, false)
	form.priority.SetText(strconv.FormatInt(entity.Priority, 10))
	if entity.Kind == domain.KindSubtask || entity.Kind == domain.KindBug {
		form.result.SetLabel(l10n.Tr("tui.result")).SetText(entity.Result)
		form.Form.AddFormItem(form.result)
	}
	form.parentID = entity.ParentID
	form.updateParents()
	form.show(l10n.Tr("tui.edit_entity"))
	return form
}

func (a *App) ShowMove(id domain.ID) *EntityForm {
	entity, err := a.Service.Get(id)
	if err != nil {
		a.setError(err)
		return nil
	}
	form := newEntityForm(a, formMove)
	form.entityID = id
	form.version, _ = a.Service.Version(id)
	form.kind.SetCurrentOption(kindIndex(entity.Kind))
	form.parentID = entity.ParentID
	form.updateParents()
	form.show(l10n.Tr("tui.move_entity"))
	return form
}

func newEntityForm(app *App, mode formMode) *EntityForm {
	view := &entityFormView{focusedForm: newFocusedForm(app)}
	entityForm := &EntityForm{
		app: app, Form: view, kind: tview.NewDropDown(),
		title: tview.NewInputField(), description: newScrollableTextArea(app),
		priority: tview.NewInputField(), result: tview.NewInputField(), parent: tview.NewDropDown(), mode: mode,
	}
	view.description = entityForm.description
	entityForm.kind.SetLabel(selectorLabel(l10n.Tr("tui.kind"))).SetOptions(localizedKindOptions(), nil).
		SetSelectedFunc(func(_ string, index int) {
			if mode == formCreate {
				entityForm.updateParents()
				entityForm.setDefaultPriority()
			}
		})
	entityForm.title.SetLabel(l10n.Tr("tui.title"))
	entityForm.description.SetLabel(l10n.Tr("tui.description"))
	entityForm.priority.SetLabel(l10n.Tr("tui.priority") + " ").SetFieldWidth(20)
	entityForm.parent.SetLabel(selectorLabel(l10n.Tr("tui.parent")))
	switch mode {
	case formCreate:
		entityForm.Form.AddFormItem(app.formItem(entityForm.kind)).
			AddFormItem(entityForm.title).
			AddFormItem(entityForm.description).
			AddFormItem(entityForm.priority).
			AddFormItem(app.formItem(entityForm.parent))
	case formEdit:
		entityForm.Form.AddFormItem(entityForm.title).
			AddFormItem(entityForm.description).
			AddFormItem(entityForm.priority)
	case formMove:
		entityForm.Form.AddFormItem(app.formItem(entityForm.parent))
	}
	entityForm.Form.AddButton(app.iconText(iconSave, l10n.Tr("tui.save")), func() {
		if err := entityForm.save(); err != nil {
			app.setError(err)
		}
	}).
		AddButton(app.iconText(iconCancel, l10n.Tr("tui.cancel")), entityForm.cancel)
	entityForm.saveButton = entityForm.Form.GetButton(0)
	entityForm.cancelButton = entityForm.Form.GetButton(1)
	entityForm.Form.SetButtonsAlign(tview.AlignCenter)
	entityForm.Form.SetBorder(true)
	entityForm.Form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape && !anyDropDownOpen(entityForm.Form.focusedForm) {
			entityForm.cancel()
			return nil
		}
		return event
	})
	return entityForm
}

func (f *EntityForm) setDefaultPriority() {
	kind := domain.Kind([]string{"epic", "story", "task", "subtask", "bug"}[currentKindIndex(f.kind)])
	priority, err := f.app.Config.Int("default_priority." + string(kind))
	if err != nil {
		f.app.setError(err)
		f.priority.SetText("")
		return
	}
	f.priority.SetText(strconv.Itoa(priority))
}

func (f *EntityForm) save() (err error) {
	defer func() {
		if err != nil {
			f.app.setError(err)
		}
	}()
	priority := domain.DefaultPriority
	if f.mode != formMove {
		if strings.TrimSpace(f.title.GetText()) == "" {
			return fmt.Errorf("%s", l10n.Tr("error.title_required"))
		}
		priority, err = strconv.ParseInt(strings.TrimSpace(f.priority.GetText()), 10, 64)
		if err != nil || priority < 0 {
			return fmt.Errorf("%s", l10n.Tr("error.priority_nonnegative"))
		}
	}
	parentIndex, _ := f.parent.GetCurrentOption()
	if parentIndex >= 0 && parentIndex < len(f.parentIDs) {
		f.parentID = f.parentIDs[parentIndex]
	}
	ctx := context.Background()
	switch f.mode {
	case formCreate:
		entity, err := f.app.Service.Create(ctx, service.CreateInput{
			Kind:  domain.Kind([]string{"epic", "story", "task", "subtask", "bug"}[currentKindIndex(f.kind)]),
			Title: f.title.GetText(), Description: f.description.GetText(),
			Priority: &priority, ParentID: f.parentID,
		})
		if err != nil {
			return err
		}
		f.close()
		f.app.Refresh()
		f.app.selectNode(entity.ID)
		return nil
	case formEdit:
		title, description := f.title.GetText(), f.description.GetText()
		input := service.UpdateInput{Title: &title, Description: &description, Priority: &priority, ExpectedVersion: &f.version}
		if kind := domain.Kind([]string{"epic", "story", "task", "subtask", "bug"}[currentKindIndex(f.kind)]); kind == domain.KindSubtask || kind == domain.KindBug {
			result := f.result.GetText()
			input.Result = &result
		}
		if err := f.app.Service.Update(ctx, f.entityID, input); err != nil {
			return err
		}
	case formMove:
		if err := f.app.Service.MoveWithVersion(ctx, f.entityID, f.parentID, &f.version); err != nil {
			return err
		}
	}
	f.close()
	f.app.Refresh()
	f.app.selectNode(f.entityID)
	return nil
}

func (f *EntityForm) cancel() {
	f.close()
}

func (f *EntityForm) close() {
	f.app.Pages.RemovePage("entity-form")
	f.app.Pages.SwitchToPage("main")
	f.app.activeForm = nil
	f.app.Application.SetFocus(f.app.Tree)
}

func (f *EntityForm) show(title string) {
	action := ActionCreate
	if f.mode == formEdit {
		action = ActionEdit
	} else if f.mode == formMove {
		action = ActionMove
	}
	f.Form.SetTitle(f.app.symbolTitle(iconForAction(action), title))
	f.app.activeForm = f
	f.app.Pages.AddAndSwitchToPage("entity-form", f.Form, true)
	f.app.Application.SetFocus(f.Form)
}

func (f *EntityForm) updateParents() {
	kind := domain.Kind([]string{"epic", "story", "task", "subtask", "bug"}[currentKindIndex(f.kind)])
	if f.mode != formCreate {
		entity, _ := f.app.Service.Get(f.entityID)
		if entity != nil {
			kind = entity.Kind
		}
	}
	entities := f.app.Service.Entities()
	ids := make([]domain.ID, 0, len(entities))
	for id, entity := range entities {
		if domain.IsHidden(id, entities) || entity.ID == f.entityID {
			continue
		}
		if domain.IsDone(entities, id) && id != f.parentID {
			continue
		}
		candidate := &domain.Entity{ID: f.entityID, Kind: kind}
		if err := domain.ValidateParent(candidate, entity); err == nil {
			ids = append(ids, id)
		}
	}
	if kind == domain.KindEpic {
		f.parentIDs = nil
		f.parent.SetOptions([]string{l10n.Tr("tui.none")}, nil)
		f.parent.SetCurrentOption(0)
		f.parentID = ""
		return
	}
	options := make([]string, 0, len(ids))
	sort.Slice(ids, func(i, j int) bool {
		left, right := entities[ids[i]], entities[ids[j]]
		if left.Kind != right.Kind {
			return kindIndex(left.Kind) < kindIndex(right.Kind)
		}
		if left.Title != right.Title {
			return left.Title < right.Title
		}
		if left.Priority != right.Priority {
			return left.Priority < right.Priority
		}
		return ids[i] < ids[j]
	})
	f.parentIDs = append([]domain.ID(nil), ids...)
	current := 0
	for index, id := range ids {
		options = append(options, fmt.Sprintf("%s %s", id, entities[id].Title))
		if id == f.parentID {
			current = index
		}
	}
	f.parent.SetOptions(options, func(_ string, index int) {
		if index >= 0 && index < len(ids) {
			f.parentID = ids[index]
		}
	})
	if len(ids) > 0 {
		f.parent.SetCurrentOption(current)
		f.parentID = ids[current]
	}
}

func currentKindIndex(dropdown *tview.DropDown) int {
	index, _ := dropdown.GetCurrentOption()
	if index < 0 {
		return 0
	}
	return index
}

func kindIndex(kind domain.Kind) int {
	for index, candidate := range []domain.Kind{domain.KindEpic, domain.KindStory, domain.KindTask, domain.KindSubtask, domain.KindBug} {
		if candidate == kind {
			return index
		}
	}
	return 0
}

func (a *App) setError(err error) {
	a.Status.SetTextColor(a.ColorTheme.Error)
	a.Status.SetText(l10n.Tr("tui.error") + " " + err.Error())
}

func (a *App) setWarning(text string) {
	a.Status.SetTextColor(a.ColorTheme.Error)
	a.Status.SetText(l10n.Tr("tui.warning") + " " + text)
}
