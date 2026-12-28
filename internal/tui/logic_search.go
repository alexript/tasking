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
	if err := s.screen.openLogicLocation(match.Layer, match.File, match.Line); err != nil {
		s.app.setError(err)
	}
}

func (s *LogicSourcesScreen) openLogicLocation(layer logic.Layer, name string, line int) error {
	return s.openLogicLocationMode(layer, name, line, true)
}

func (s *LogicSourcesScreen) openLogicLocationMode(layer logic.Layer, name string, line int, editable bool) error {
	for _, entry := range s.entries {
		if entry.header || entry.file.Layer != layer || entry.file.Name != name {
			continue
		}
		buffer := s.openBuffer(entry.file)
		if buffer == nil {
			return nil
		}
		if editable {
			s.showBuffer(buffer)
		} else {
			s.showInViewer(buffer)
		}
		if s.active == nil {
			return nil
		}
		s.active.view.scrollRow = line - 1
		s.active.view.cursorLine = line - 1
		s.navigation.visit(logicNavigationLocation{page: s.app.mode, layer: layer, file: name, line: line})
		if s.app.mode == "logic-file" && s.viewer != nil {
			s.viewer.view.ScrollTo(line-1, 0)
			return nil
		}
		if s.app.mode == "logic-editor" && s.editor != nil {
			s.editor.jumpToLine(line)
		}
		return nil
	}
	return fmt.Errorf("logic: no source %s/%s", layer, name)
}

// Close removes the search page and returns the focus to the sources list.
func (s *LogicSearchScreen) Close() {
	s.app.Pages.RemovePage("logic-search")
	s.app.Pages.SwitchToPage("logic")
	s.app.Application.SetFocus(s.screen.List)
}
