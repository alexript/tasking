package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// LogicSearchScreen searches the occurrences of a query across every logic
// source layer and jumps to the selected match in the viewer or editor.
// The search runs over the in-memory layer sources through the application
// service, so it never touches a disk index.
type LogicSearchScreen struct {
	app             *App
	screen          *LogicSourcesScreen
	Layout          *tview.Flex
	Input           *tview.InputField
	List            *tview.List
	matches         []service.LogicMatch
	definitionsOnly bool
}

// ShowLogicSearch opens the search page over the logic sources screen.
func (s *LogicSourcesScreen) ShowLogicSearch() *LogicSearchScreen {
	search := &LogicSearchScreen{
		app: s.app, screen: s,
		Input: tview.NewInputField(), List: tview.NewList(),
	}
	search.Input.SetLabel(l10n.Tr("tui.logic_search_label"))
	search.List.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionLogicSearch), l10n.Tr("tui.logic_search_title")))
	search.List.ShowSecondaryText(false)
	search.Layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(search.Input, 1, 0, true).
		AddItem(search.List, 0, 1, false).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.logic_search_footer")), 1, 0, false)
	search.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			search.Close()
			return nil
		}
		if event.Key() == tcell.KeyEnter && search.Input.HasFocus() {
			s.app.Application.SetFocus(search.List)
			return nil
		}
		if event.Key() == tcell.KeyCtrlD {
			search.definitionsOnly = !search.definitionsOnly
			search.filter(search.Input.GetText())
			return nil
		}
		return event
	})
	search.Input.SetChangedFunc(search.filter)
	search.List.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		if index < 0 || index >= len(search.matches) {
			return
		}
		search.jump(search.matches[index])
	})
	s.app.Pages.AddAndSwitchToPage("logic-search", search.Layout, true)
	s.app.Application.SetFocus(search.Input)
	return search
}

func (s *LogicSearchScreen) filter(text string) {
	query := strings.TrimSpace(text)
	if s.definitionsOnly {
		s.matches = s.app.Service.SearchLogicDefinitions(query)
	} else {
		s.matches = s.app.Service.SearchLogicSources(query)
	}
	s.refresh()
}

// refresh repopulates the result list from the current matches, keeping the
// deterministic service order.
func (s *LogicSearchScreen) refresh() {
	s.List.Clear()
	if len(s.matches) == 0 {
		s.List.AddItem(l10n.Tr("tui.logic_no_matches"), "", 0, nil)
		return
	}
	for _, match := range s.matches {
		match := match
		label := fmt.Sprintf("%s/%s:%d: %s", match.Layer, match.File, match.Line, strings.TrimSpace(match.Text))
		s.List.AddItem(label, "", 0, nil)
	}
}

// jump closes the search and opens the match location: the buffer of the
// file in the viewer or editor, scrolled to the match line.
func (s *LogicSearchScreen) jump(match service.LogicMatch) {
	s.Close()
	for _, entry := range s.screen.entries {
		if entry.header || entry.file.Layer != match.Layer || entry.file.Name != match.File {
			continue
		}
		s.screen.showBuffer(s.screen.buffers.open(entry.file))
		if s.screen.active == nil {
			return
		}
		s.screen.active.view.scrollRow = match.Line - 1
		s.screen.active.view.cursorLine = match.Line - 1
		if s.app.mode == "logic-file" && s.screen.viewer != nil {
			s.screen.viewer.view.ScrollTo(match.Line-1, 0)
			return
		}
		if s.app.mode == "logic-editor" && s.screen.editor != nil {
			s.screen.editor.jumpToLine(match.Line)
		}
		return
	}
	s.app.setError(fmt.Errorf("logic: no source %s/%s", match.Layer, match.File))
}

// Close removes the search page and returns the focus to the sources list.
func (s *LogicSearchScreen) Close() {
	s.app.Pages.RemovePage("logic-search")
	s.app.Pages.SwitchToPage("logic")
	s.app.Application.SetFocus(s.screen.List)
}
