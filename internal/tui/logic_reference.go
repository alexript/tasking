package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionLogicReference ActionID = "logic.reference"

type logicReferenceEntry struct {
	name          string
	signature     string
	description   string
	example       string
	exampleResult string
	hook          *logic.HookPoint
	origin        service.LogicDefinitionOrigin
	hasOrigin     bool
}

type LogicReferenceScreen struct {
	app        *App
	Layout     *tview.Flex
	Input      *tview.InputField
	List       *tview.List
	Details    *tview.TextView
	primitives []logic.Primitive
	hooks      []logic.HookPoint
	entries    []logicReferenceEntry
	filtered   []logicReferenceEntry
	returnMode string
}

func (a *App) ShowLogicReference() *LogicReferenceScreen {
	return a.showLogicReference("")
}

func (a *App) showLogicReference(query string) *LogicReferenceScreen {
	if a.activeLogicSources != nil {
		a.activeLogicSources.recordCurrentNavigation()
	}
	reference := a.Service.LogicReference()
	screen := &LogicReferenceScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Input: tview.NewInputField(), List: tview.NewList(), Details: tview.NewTextView(),
		primitives: reference.Primitives, hooks: reference.Hooks, returnMode: a.mode,
	}
	screen.entries = logicReferenceEntries(reference, a.Service.LogicDefinitions())
	screen.Input.SetLabel(l10n.Tr("tui.logic_reference_search"))
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionLogic), l10n.Tr("tui.logic_reference_title")))
	screen.List.ShowSecondaryText(true)
	screen.Details.SetWrap(true).SetBorder(true).SetTitle(l10n.Tr("tui.logic_reference_details"))
	body := tview.NewFlex().AddItem(screen.List, 0, 1, true).AddItem(screen.Details, 0, 2, false)
	screen.Layout.AddItem(screen.Input, 1, 0, true).AddItem(body, 0, 1, false).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.logic_reference_footer")), 1, 0, false)
	screen.Layout.SetInputCapture(screen.handleInput)
	screen.Input.SetChangedFunc(screen.filter)
	screen.List.SetChangedFunc(func(index int, _, _ string, _ rune) { screen.showEntry(index) })
	screen.List.SetSelectedFunc(func(index int, _, _ string, _ rune) { screen.openEntry(index) })
	a.activeLogicReference = screen
	screen.Input.SetText(query)
	screen.filter(query)
	a.Pages.AddAndSwitchToPage("logic-reference", screen.Layout, true)
	a.Application.SetFocus(screen.Input)
	if a.activeLogicSources != nil {
		a.activeLogicSources.recordCurrentNavigation()
	}
	return screen
}

func logicReferenceEntries(reference logic.Reference, origins []service.LogicDefinitionOrigin) []logicReferenceEntry {
	winners := make(map[string]service.LogicDefinitionOrigin)
	for _, origin := range origins {
		if origin.Winner {
			winners[origin.Name] = origin
		}
	}
	entries := make([]logicReferenceEntry, 0, len(reference.Primitives)+len(reference.Hooks))
	for _, primitive := range reference.Primitives {
		entries = append(entries, logicReferenceEntry{
			name: primitive.Name, signature: primitive.Signature(), description: primitive.Description,
			example: primitive.Example, exampleResult: primitive.ExampleResult,
		})
	}
	for _, hook := range reference.Hooks {
		hook := hook
		entry := logicReferenceEntry{name: hook.Name, signature: hook.Signature(), description: hook.Description, example: hook.Example, hook: &hook}
		if origin, ok := winners[hook.Name]; ok {
			entry.origin = origin
			entry.hasOrigin = true
		}
		entries = append(entries, entry)
	}
	return entries
}

func (s *LogicReferenceScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
	if s.app.activeLogicSources != nil {
		if event.Key() == tcell.KeyLeft && event.Modifiers()&tcell.ModAlt != 0 {
			s.app.activeLogicSources.navigateBack()
			return nil
		}
		if event.Key() == tcell.KeyRight && event.Modifiers()&tcell.ModAlt != 0 {
			s.app.activeLogicSources.navigateForward()
			return nil
		}
	}
	if event.Key() == tcell.KeyEscape {
		s.Close()
		return nil
	}
	if event.Key() == tcell.KeyEnter && s.Input.HasFocus() {
		s.app.Application.SetFocus(s.List)
		return nil
	}
	return event
}

func (s *LogicReferenceScreen) filter(text string) {
	query := strings.ToLower(strings.TrimSpace(text))
	s.filtered = nil
	for _, entry := range s.entries {
		haystack := strings.ToLower(strings.Join([]string{
			entry.name, entry.signature, entry.description, entry.example, entry.exampleResult,
		}, "\n"))
		if query == "" || strings.Contains(haystack, query) {
			s.filtered = append(s.filtered, entry)
		}
	}
	s.List.Clear()
	if len(s.filtered) == 0 {
		s.List.AddItem(l10n.Tr("tui.logic_reference_empty"), "", 0, nil)
		s.Details.SetText("")
		return
	}
	for _, entry := range s.filtered {
		s.List.AddItem(entry.name, entry.signature, 0, nil)
	}
	s.List.SetCurrentItem(0)
	s.showEntry(0)
}

func (s *LogicReferenceScreen) showEntry(index int) {
	if index < 0 || index >= len(s.filtered) {
		s.Details.SetText("")
		return
	}
	entry := s.filtered[index]
	text := fmt.Sprintf("%s\n\n%s", entry.signature, entry.description)
	if entry.hook != nil {
		origin := ""
		if entry.hasOrigin {
			origin = fmt.Sprintf("%s/%s:%d", entry.origin.Layer, entry.origin.File, entry.origin.Line)
		}
		text += fmt.Sprintf("\n\n%s", l10n.Tr("tui.logic_reference_hook_details", entry.hook.Mode, strings.Join(entry.hook.Allowed, ", "), origin))
	}
	if entry.example != "" {
		text += fmt.Sprintf("\n\n%s:\n%s", l10n.Tr("tui.logic_reference_example"), entry.example)
		if entry.exampleResult != "" {
			text += " -> " + entry.exampleResult
		}
	}
	s.Details.SetText(text)
}

func (s *LogicReferenceScreen) openEntry(index int) {
	if index < 0 || index >= len(s.filtered) {
		return
	}
	entry := s.filtered[index]
	if s.app.activeLogicSources != nil {
		s.app.activeLogicSources.recordCurrentNavigation()
	}
	if entry.hook != nil {
		origin, ok := s.app.Service.LogicDefinitionByName(entry.name)
		if !ok {
			s.app.setError(fmt.Errorf("logic: no active definition for %s", entry.name))
			return
		}
		s.Close()
		sources := s.app.activeLogicSources
		if sources == nil {
			sources = s.app.ShowLogicSources()
		}
		if err := sources.openLogicLocation(origin.Layer, origin.File, origin.Line); err != nil {
			s.app.setError(err)
		}
		return
	}
	matches := s.app.Service.SearchLogicSources(entry.name)
	if len(matches) == 0 {
		s.app.setError(fmt.Errorf("logic: no source usage for %s", entry.name))
		return
	}
	s.Close()
	sources := s.app.activeLogicSources
	if sources == nil {
		sources = s.app.ShowLogicSources()
	}
	if err := sources.openLogicLocation(matches[0].Layer, matches[0].File, matches[0].Line); err != nil {
		s.app.setError(err)
	}
}

func (s *LogicReferenceScreen) Close() {
	s.app.activeLogicReference = nil
	s.app.Pages.RemovePage("logic-reference")
	if s.app.activeLogicSources != nil {
		switch s.returnMode {
		case "logic-file":
			if s.app.activeLogicFile != nil {
				s.app.Pages.SwitchToPage("logic-file")
				s.app.Application.SetFocus(s.app.activeLogicFile)
				return
			}
		case "logic-editor":
			if s.app.activeLogicEditor != nil {
				s.app.Pages.SwitchToPage("logic-editor")
				s.app.Application.SetFocus(s.app.activeLogicEditor.Area)
				return
			}
		}
		s.app.Pages.SwitchToPage("logic")
		s.app.Application.SetFocus(s.app.activeLogicSources.List)
		return
	}
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}
