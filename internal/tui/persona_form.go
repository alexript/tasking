package tui

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// PersonaForm is the structured editor for persona resources: the id, version,
// name, description, and experience fields of the persona schema. The id is
// stable after creation and matches the file name; Ctrl+P previews the persona
// without YAML noise and Ctrl+D opens a duplicate with a fresh id.
type PersonaForm struct {
	app         *App
	Form        *tview.Form
	id          *tview.InputField
	version     *tview.InputField
	name        *tview.InputField
	description *tview.TextArea
	experience  *tview.TextArea

	creatingNow bool
	path        string
	fileVersion storage.Version
	goals       []string
}

func (a *App) ShowPersonaForm(name string) (*PersonaForm, error) {
	snapshot, err := a.Service.ReadUXResource(name)
	if err != nil {
		return nil, err
	}
	if !snapshot.Version.Exists {
		return nil, fmt.Errorf("UX resource %q does not exist", name)
	}
	persona, err := ux.ParseResource[ux.Persona](name, bytes.NewReader(snapshot.Content))
	if err != nil {
		return nil, err
	}
	form := a.newPersonaForm(false)
	form.path = name
	form.fileVersion = snapshot.Version
	form.goals = append([]string(nil), persona.Goals...)
	form.id.SetText(persona.ID)
	form.version.SetText(strconv.Itoa(persona.Version))
	form.name.SetText(persona.Name)
	form.description.SetText(persona.Description, true)
	form.experience.SetText(persona.Experience, true)
	form.show(l10n.Tr("tui.persona", form.path))
	return form, nil
}

func (a *App) ShowPersonaCreate() (*PersonaForm, error) {
	id, err := ux.NewResourceID("persona")
	if err != nil {
		return nil, err
	}
	form := a.newPersonaForm(true)
	form.id.SetText(id)
	form.version.SetText(strconv.Itoa(ux.CurrentPersonaVersion))
	form.show(l10n.Tr("tui.persona_create"))
	return form, nil
}

// readonlyInput blocks editing of a form input field while keeping form
// navigation keys working.
func readonlyInput(field *tview.InputField) {
	field.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyBacktab, tcell.KeyEnter, tcell.KeyEscape:
			return event
		}
		return nil
	})
}

func (a *App) newPersonaForm(creating bool) *PersonaForm {
	form := &PersonaForm{
		app: a, Form: tview.NewForm(),
		id: tview.NewInputField(), version: tview.NewInputField(), name: tview.NewInputField(),
		description: tview.NewTextArea(), experience: tview.NewTextArea(),
	}
	form.id.SetLabel(l10n.Tr("tui.persona_id")).SetFieldWidth(40)
	form.version.SetLabel(l10n.Tr("tui.persona_version")).SetFieldWidth(8)
	form.name.SetLabel(l10n.Tr("tui.persona_name")).SetFieldWidth(40)
	form.description.SetLabel(l10n.Tr("tui.description"))
	form.experience.SetLabel(l10n.Tr("tui.persona_experience_label"))
	if creating {
		form.creatingNow = true
	} else {
		readonlyInput(form.id)
	}
	readonlyInput(form.version)
	form.Form.AddFormItem(form.id).
		AddFormItem(form.version).
		AddFormItem(form.name).
		AddFormItem(form.description).
		AddFormItem(form.experience)
	form.Form.AddButton(a.iconText(iconSave, l10n.Tr("tui.save")), func() {
		if err := form.save(); err != nil {
			a.setError(err)
		}
	}).
		AddButton(a.iconText(iconCancel, l10n.Tr("tui.cancel")), form.cancel)
	form.Form.SetButtonsAlign(tview.AlignCenter)
	form.Form.SetBorder(true)
	form.Form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			form.cancel()
			return nil
		case tcell.KeyCtrlP:
			form.showPreview()
			return nil
		case tcell.KeyCtrlD:
			form.duplicate()
			return nil
		}
		return event
	})
	a.styleForm(form.Form)
	return form
}

func (f *PersonaForm) save() error {
	persona := ux.Persona{
		Version:     ux.CurrentPersonaVersion,
		Name:        f.name.GetText(),
		Description: f.description.GetText(),
		Experience:  f.experience.GetText(),
		Goals:       f.goals,
	}
	if strings.TrimSpace(persona.Name) == "" {
		return fmt.Errorf("%s", l10n.Tr("error.persona_name_required"))
	}
	persona.ID = strings.TrimSpace(f.id.GetText())
	if !ux.ValidResourceID(persona.ID) {
		return fmt.Errorf("%s", l10n.Tr("error.persona_id_invalid"))
	}
	content, err := ux.MarshalPersona(persona)
	if err != nil {
		return err
	}
	ctx := context.Background()
	if f.creatingNow {
		f.path = ".tasking/ux/personas/" + persona.ID + ".yaml"
		if err := f.app.Service.CreateUXResource(ctx, f.path, content); err != nil {
			return err
		}
		f.creatingNow = false
		readonlyInput(f.id)
	} else {
		version := f.fileVersion
		if err := f.app.Service.WriteUXResources(ctx, []service.UXResourceInput{
			{Path: f.path, Content: content, ExpectedVersion: &version},
		}); err != nil {
			return err
		}
	}
	if snapshot, err := f.app.Service.ReadUXResource(f.path); err == nil {
		f.fileVersion = snapshot.Version
	}
	f.close()
	f.app.Refresh()
	if browser := f.app.activeUXResources; browser != nil {
		browser.Refresh()
	}
	f.app.Status.SetText(l10n.Tr("tui.resource_saved"))
	return nil
}

func (f *PersonaForm) cancel() {
	f.close()
}

func (f *PersonaForm) close() {
	f.app.Pages.RemovePage("persona-form")
	f.app.Pages.RemovePage("persona-preview")
	f.app.activePersonaForm = nil
	if browser := f.app.activeUXResources; browser != nil {
		f.app.Pages.SwitchToPage("ux-resources")
		f.app.Application.SetFocus(browser.Filter)
		return
	}
	f.app.Pages.SwitchToPage("main")
	f.app.Application.SetFocus(f.app.Tree)
}

func (f *PersonaForm) show(title string) {
	f.Form.SetTitle(f.app.symbolTitle(iconForAction(ActionDocuments), title))
	f.app.activePersonaForm = f
	f.app.Pages.AddAndSwitchToPage("persona-form", f.Form, true)
	f.app.Application.SetFocus(f.Form)
}

func (f *PersonaForm) showPreview() {
	view := tview.NewTextView().SetWrap(true).SetDynamicColors(true)
	view.SetBorder(true).SetTitle(f.app.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.resource_preview")))
	view.SetText(renderMarkdown(personaPreviewMarkdown(f.persona()), textViewWidth(view), f.app.ColorTheme))
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyCtrlP {
			f.closePreview()
			return nil
		}
		return event
	})
	f.app.Pages.AddAndSwitchToPage("persona-preview", view, true)
	f.app.Application.SetFocus(view)
}

func (f *PersonaForm) closePreview() {
	f.app.Pages.RemovePage("persona-preview")
	f.app.Pages.SwitchToPage("persona-form")
	f.app.Application.SetFocus(f.Form)
}

// duplicate opens a create form prefilled with the current field values and a
// fresh id; the original persona is unchanged until the copy is saved.
func (f *PersonaForm) duplicate() {
	id, err := ux.NewResourceID("persona")
	if err != nil {
		f.app.setError(err)
		return
	}
	form := f.app.newPersonaForm(true)
	form.id.SetText(id)
	form.version.SetText(strconv.Itoa(ux.CurrentPersonaVersion))
	form.name.SetText(f.name.GetText())
	form.description.SetText(f.description.GetText(), true)
	form.experience.SetText(f.experience.GetText(), true)
	form.goals = append([]string(nil), f.goals...)
	f.close()
	form.show(l10n.Tr("tui.persona_create"))
}

func (f *PersonaForm) persona() ux.Persona {
	return ux.Persona{
		ID:          f.id.GetText(),
		Version:     ux.CurrentPersonaVersion,
		Name:        f.name.GetText(),
		Description: f.description.GetText(),
		Experience:  f.experience.GetText(),
		Goals:       f.goals,
	}
}

// personaPreviewMarkdown renders the persona as plain Markdown without YAML
// front matter and keys.
func personaPreviewMarkdown(persona ux.Persona) string {
	var b strings.Builder
	b.WriteString("# " + persona.Name + "\n\n")
	if description := strings.TrimSpace(persona.Description); description != "" {
		b.WriteString(description + "\n\n")
	}
	if experience := strings.TrimSpace(persona.Experience); experience != "" {
		b.WriteString("## " + strings.TrimSpace(l10n.Tr("tui.persona_experience_heading")) + "\n\n")
		b.WriteString(experience + "\n\n")
	}
	if len(persona.Goals) > 0 {
		b.WriteString("## " + strings.TrimSpace(l10n.Tr("tui.persona_goals_heading")) + "\n\n")
		for _, goal := range persona.Goals {
			b.WriteString("- " + strings.TrimSpace(goal) + "\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}
