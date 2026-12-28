package tui

import (
	"errors"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type logicDiffScreen struct {
	app         *App
	sources     *LogicSourcesScreen
	layout      *tview.Flex
	view        *tview.TextView
	buffer      *logicBuffer
	definitions []logic.Definition
	definition  int
	pair        int
	report      service.LogicDiffReport
	changes     []int
	current     int
	returnMode  string
}

var logicDiffPairs = [][2]logic.Layer{
	{logic.LayerBuiltin, logic.LayerPersonal},
	{logic.LayerBuiltin, logic.LayerProject},
	{logic.LayerPersonal, logic.LayerProject},
}

func (s *LogicSourcesScreen) ShowLogicDiff() *logicDiffScreen {
	if s.app.activeLogicDiff != nil {
		return s.app.activeLogicDiff
	}
	buffer := s.active
	if buffer == nil {
		file, ok := s.fileAt(s.List.GetCurrentItem())
		if !ok {
			return nil
		}
		buffer = s.openBuffer(file)
		if buffer == nil {
			return nil
		}
	}
	pair := 0
	if buffer.layer == logic.LayerProject {
		pair = 2
	}
	screen := &logicDiffScreen{
		app: s.app, sources: s, buffer: buffer, definition: -1, current: -1, pair: pair,
		definitions: logic.ScanDefinitions(buffer.content), returnMode: s.app.mode,
	}
	screen.view = tview.NewTextView().SetDynamicColors(true).SetWrap(false)
	screen.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(screen.view, 0, 1, true).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.logic_diff_footer")), 1, 0, false)
	screen.layout.SetInputCapture(screen.handleInput)
	screen.render()
	s.app.activeLogicDiff = screen
	s.app.Pages.AddAndSwitchToPage("logic-diff", screen.layout, true)
	s.app.Application.SetFocus(screen.view)
	return screen
}

func (s *logicDiffScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyEscape {
		s.close()
		return nil
	}
	if event.Key() == tcell.KeyRune {
		switch event.Rune() {
		case 'p':
			s.pair = (s.pair + 1) % len(logicDiffPairs)
			s.current = -1
			s.render()
			return nil
		case 'd':
			if len(s.definitions) > 0 {
				s.definition = (s.definition + 2) % (len(s.definitions) + 1)
				if s.definition == 0 {
					s.definition = -1
				} else {
					s.definition--
				}
				s.current = -1
				s.render()
			}
			return nil
		case 'n':
			s.moveChange(1)
			return nil
		case 'N':
			s.moveChange(-1)
			return nil
		case 'c':
			s.copySource()
			return nil
		case 'C':
			s.copyDefinition()
			return nil
		}
	}
	return event
}

func (s *logicDiffScreen) render() {
	pair := logicDiffPairs[s.pair]
	var report service.LogicDiffReport
	var err error
	if s.definition >= 0 {
		report, err = s.app.Service.DiffLogicDefinition(pair[0], pair[1], s.definitions[s.definition].Name)
	} else {
		report, err = s.app.Service.DiffLogicSource(pair[0], pair[1], s.buffer.name)
	}
	if err != nil {
		s.app.setError(err)
		return
	}
	s.report = report
	title := s.buffer.name
	if s.definition >= 0 {
		title = s.definitions[s.definition].Name
	}
	s.view.SetTitle(s.app.symbolTitle(iconForAction(ActionLogic), l10n.Tr("tui.logic_diff_title", title, pair[0], pair[1])))
	var content strings.Builder
	if report.Equal {
		content.WriteString(l10n.Tr("tui.logic_diff_equal"))
	}
	s.changes = s.changes[:0]
	for index, line := range report.Lines {
		prefix, color := "  ", s.app.ColorTheme.Styles.PrimaryTextColor
		switch line.Kind {
		case service.LogicDiffAdded:
			prefix, color = "+ ", s.app.ColorTheme.Accent
		case service.LogicDiffRemoved:
			prefix, color = "- ", s.app.ColorTheme.Error
		}
		content.WriteString(semanticText(prefix+line.Text, color))
		content.WriteByte('\n')
		if line.Kind != service.LogicDiffContext {
			s.changes = append(s.changes, index)
		}
	}
	s.view.SetText(content.String())
	if len(s.changes) > 0 {
		if s.current < 0 {
			s.current = 0
		}
		s.view.ScrollTo(s.changes[s.current], 0)
	} else {
		s.current = -1
		s.view.ScrollTo(0, 0)
	}
}

func (s *logicDiffScreen) moveChange(step int) {
	if len(s.changes) == 0 {
		return
	}
	next := s.current + step
	if next < 0 {
		next = 0
	}
	if next >= len(s.changes) {
		next = len(s.changes) - 1
	}
	s.current = next
	s.view.ScrollTo(s.changes[s.current], 0)
}

func (s *logicDiffScreen) copySource() {
	pair := logicDiffPairs[s.pair]
	if _, err := s.app.Service.CopyLogicSource(pair[0], pair[1], s.buffer.name); err != nil {
		s.app.setError(err)
		return
	}
	s.app.Status.SetText(l10n.Tr("tui.logic_copied", s.buffer.name, logicLayerName(pair[1])))
	s.sources.Refresh()
	s.render()
}

func (s *logicDiffScreen) copyDefinition() {
	if s.definition < 0 {
		s.app.setError(errors.New(l10n.Tr("tui.logic_copy_definition_required")))
		return
	}
	pair := logicDiffPairs[s.pair]
	name := s.definitions[s.definition].Name
	if _, err := s.app.Service.CopyLogicDefinition(pair[0], pair[1], name); err != nil {
		s.app.setError(err)
		return
	}
	s.app.Status.SetText(l10n.Tr("tui.logic_definition_copied", name, logicLayerName(pair[1])))
	s.sources.Refresh()
	s.render()
}

func (s *logicDiffScreen) close() {
	s.app.activeLogicDiff = nil
	s.app.Pages.RemovePage("logic-diff")
	if s.returnMode == "logic-editor" && s.sources.editor != nil {
		s.app.Pages.SwitchToPage("logic-editor")
		s.app.Application.SetFocus(s.sources.editor.Area)
		return
	}
	if s.returnMode == "logic-file" && s.sources.viewer != nil {
		s.app.Pages.SwitchToPage("logic-file")
		s.app.Application.SetFocus(s.sources.viewer.view)
		return
	}
	s.app.Pages.SwitchToPage("logic")
	s.app.Application.SetFocus(s.sources.List)
}
