package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type logicQuickOpenScreen struct {
	app     *App
	sources *LogicSourcesScreen
	Layout  *tview.Flex
	Input   *tview.InputField
	List    *tview.List
	matches []service.LogicFileMatch
}

func (s *LogicSourcesScreen) ShowLogicQuickOpen() *logicQuickOpenScreen {
	screen := &logicQuickOpenScreen{
		app: s.app, sources: s,
		Input: tview.NewInputField(), List: tview.NewList(),
	}
	screen.Input.SetLabel(l10n.Tr("tui.logic_quick_open_label"))
	screen.List.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionLogic), l10n.Tr("tui.logic_quick_open_title")))
	screen.List.ShowSecondaryText(false)
	screen.Layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(screen.Input, 1, 0, true).
		AddItem(screen.List, 0, 1, false).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.logic_quick_open_footer")), 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.close()
			return nil
		}
		if event.Key() == tcell.KeyEnter && screen.Input.HasFocus() {
			s.app.Application.SetFocus(screen.List)
			return nil
		}
		return event
	})
	screen.Input.SetChangedFunc(screen.filter)
	screen.List.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		if index < 0 || index >= len(screen.matches) {
			return
		}
		match := screen.matches[index]
		screen.close()
		if err := s.openLogicLocation(match.File.Layer, match.File.Name, 1); err != nil {
			s.app.setError(err)
		}
	})
	screen.filter("")
	s.app.Pages.AddAndSwitchToPage("logic-quick-open", screen.Layout, true)
	s.app.Application.SetFocus(screen.Input)
	return screen
}

func (s *logicQuickOpenScreen) filter(text string) {
	s.matches = s.app.Service.SearchLogicFiles(strings.TrimSpace(text))
	s.List.Clear()
	if len(s.matches) == 0 {
		s.List.AddItem(l10n.Tr("tui.logic_no_matches"), "", 0, nil)
		return
	}
	for _, match := range s.matches {
		s.List.AddItem(fmt.Sprintf("%s/%s", match.File.Layer, match.File.Name), "", 0, nil)
	}
}

func (s *logicQuickOpenScreen) close() {
	s.app.Pages.RemovePage("logic-quick-open")
	if s.app.mode == "logic-editor" && s.sources.editor != nil {
		s.app.Pages.SwitchToPage("logic-editor")
		s.app.Application.SetFocus(s.sources.editor.Area)
		return
	}
	if s.app.mode == "logic-file" && s.sources.viewer != nil {
		s.app.Pages.SwitchToPage("logic-file")
		s.app.Application.SetFocus(s.sources.viewer.view)
		return
	}
	s.app.Pages.SwitchToPage("logic")
	s.app.Application.SetFocus(s.sources.List)
}
