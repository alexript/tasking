package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionLogicReference ActionID = "logic.reference"

type LogicReferenceScreen struct {
	app        *App
	Layout     *tview.Flex
	Input      *tview.InputField
	List       *tview.List
	Details    *tview.TextView
	primitives []logic.Primitive
	filtered   []logic.Primitive
}

func (a *App) ShowLogicReference() *LogicReferenceScreen {
	screen := &LogicReferenceScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Input: tview.NewInputField(), List: tview.NewList(), Details: tview.NewTextView(),
		primitives: a.Service.LogicReference().Primitives,
	}
	screen.Input.SetLabel(l10n.Tr("tui.logic_reference_search"))
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionLogic), l10n.Tr("tui.logic_reference_title")))
	screen.List.ShowSecondaryText(true)
	screen.Details.SetWrap(true).SetBorder(true).SetTitle(l10n.Tr("tui.logic_reference_details"))
	body := tview.NewFlex().AddItem(screen.List, 0, 1, true).AddItem(screen.Details, 0, 2, false)
	screen.Layout.AddItem(screen.Input, 1, 0, true).AddItem(body, 0, 1, false).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.logic_reference_footer")), 1, 0, false)
	screen.Layout.SetInputCapture(screen.handleInput)
	screen.Input.SetChangedFunc(screen.filter)
	screen.List.SetChangedFunc(func(index int, _, _ string, _ rune) { screen.showPrimitive(index) })
	a.activeLogicReference = screen
	screen.filter("")
	a.Pages.AddAndSwitchToPage("logic-reference", screen.Layout, true)
	a.Application.SetFocus(screen.Input)
	return screen
}

func (s *LogicReferenceScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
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
	for _, primitive := range s.primitives {
		haystack := strings.ToLower(strings.Join([]string{
			primitive.Name, primitive.Signature(), primitive.Description, primitive.Example, primitive.ExampleResult,
		}, "\n"))
		if query == "" || strings.Contains(haystack, query) {
			s.filtered = append(s.filtered, primitive)
		}
	}
	s.List.Clear()
	if len(s.filtered) == 0 {
		s.List.AddItem(l10n.Tr("tui.logic_reference_empty"), "", 0, nil)
		s.Details.SetText("")
		return
	}
	for _, primitive := range s.filtered {
		s.List.AddItem(primitive.Name, primitive.Signature(), 0, nil)
	}
	s.List.SetCurrentItem(0)
	s.showPrimitive(0)
}

func (s *LogicReferenceScreen) showPrimitive(index int) {
	if index < 0 || index >= len(s.filtered) {
		s.Details.SetText("")
		return
	}
	primitive := s.filtered[index]
	text := fmt.Sprintf("%s\n\n%s", primitive.Signature(), primitive.Description)
	if primitive.Example != "" {
		text += fmt.Sprintf("\n\n%s:\n%s -> %s", l10n.Tr("tui.logic_reference_example"), primitive.Example, primitive.ExampleResult)
	}
	s.Details.SetText(text)
}

func (s *LogicReferenceScreen) Close() {
	s.app.activeLogicReference = nil
	s.app.Pages.RemovePage("logic-reference")
	if s.app.activeLogicSources != nil {
		s.app.Pages.SwitchToPage("logic")
		s.app.Application.SetFocus(s.app.activeLogicSources.List)
		return
	}
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}
