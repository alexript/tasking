package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionLogicDiagnostics ActionID = "logic.diagnostics"

type LogicDiagnosticsScreen struct {
	app         *App
	Layout      *tview.Flex
	Table       *tview.Table
	Footer      *tview.TextView
	diagnostics []service.LogicDiagnostic
	rows        []service.LogicDiagnostic
	layer       logic.Layer
}

func (a *App) ShowLogicDiagnostics() *LogicDiagnosticsScreen {
	return a.showLogicDiagnostics(logic.Layer(-1))
}

func (a *App) showLogicDiagnostics(layer logic.Layer) *LogicDiagnosticsScreen {
	if a.activeLogicSources != nil {
		a.activeLogicSources.recordCurrentNavigation()
	}
	screen := &LogicDiagnosticsScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Table: tview.NewTable(), Footer: tview.NewTextView(), layer: layer,
	}
	screen.Table.SetFixed(1, 0).SetSelectable(true, false)
	screen.Footer.SetText(l10n.Tr("tui.logic_diagnostics_footer"))
	screen.Layout.AddItem(screen.Table, 0, 1, true).AddItem(screen.Footer, 1, 0, false)
	screen.Layout.SetInputCapture(screen.handleInput)
	a.activeLogicDiagnostics = screen
	screen.Refresh()
	a.Pages.AddAndSwitchToPage("logic-diagnostics", screen.Layout, true)
	a.Application.SetFocus(screen.Table)
	if a.activeLogicSources != nil {
		a.activeLogicSources.recordCurrentNavigation()
	}
	return screen
}

func (s *LogicDiagnosticsScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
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
	if event.Key() == tcell.KeyEnter {
		s.openSelected()
		return nil
	}
	if event.Key() == tcell.KeyRune {
		switch event.Rune() {
		case 'f':
			s.nextFilter()
			return nil
		case 'r':
			s.Reload()
			return nil
		}
	}
	return event
}

func (s *LogicDiagnosticsScreen) Refresh() {
	s.diagnostics = s.app.Service.LogicDiagnostics()
	s.render()
}

func (s *LogicDiagnosticsScreen) Reload() {
	go func() {
		report := s.app.Service.ReloadLogic()
		s.app.queueUpdate(func() {
			s.diagnostics = report.Diagnostics
			s.render()
		})
	}()
}

func (s *LogicDiagnosticsScreen) nextFilter() {
	s.layer++
	if s.layer > logic.LayerProject {
		s.layer = logic.Layer(-1)
	}
	s.render()
}

func (s *LogicDiagnosticsScreen) render() {
	s.Table.Clear()
	s.rows = s.rows[:0]
	layerName := l10n.Tr("tui.all_layers")
	if s.layer >= 0 {
		layerName = logicLayerName(s.layer)
	}
	s.Table.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionLogic), l10n.Tr("tui.logic_diagnostics")+" · "+layerName))
	for column, title := range []string{
		l10n.Tr("tui.severity"), l10n.Tr("tui.category"), l10n.Tr("tui.layer"),
		l10n.Tr("tui.source"), l10n.Tr("tui.position"), l10n.Tr("tui.message"),
	} {
		s.Table.SetCell(0, column, tview.NewTableCell(title).SetTextColor(s.app.ColorTheme.Highlight).SetSelectable(false))
	}
	row := 1
	for _, diagnostic := range s.diagnostics {
		if s.layer >= 0 && diagnostic.Layer != s.layer.String() {
			continue
		}
		subject := diagnostic.File
		if subject == "" {
			subject = diagnostic.Definition
		}
		severityColor := s.app.ColorTheme.Highlight
		if diagnostic.Severity == service.LogicDiagnosticError {
			severityColor = s.app.ColorTheme.Error
		}
		s.Table.SetCell(row, 0, tview.NewTableCell(l10n.Tr("tui.logic_diagnostic_"+string(diagnostic.Severity))).SetTextColor(severityColor))
		s.Table.SetCellSimple(row, 1, l10n.Tr("tui.logic_diagnostic_"+string(diagnostic.Category)))
		s.Table.SetCellSimple(row, 2, diagnostic.Layer)
		s.Table.SetCellSimple(row, 3, subject)
		s.Table.SetCellSimple(row, 4, diagnostic.Position)
		s.Table.SetCellSimple(row, 5, diagnostic.Message)
		s.rows = append(s.rows, diagnostic)
		row++
	}
	if row == 1 {
		s.Table.SetCell(1, 0, tview.NewTableCell(l10n.Tr("tui.logic_diagnostics_empty")).SetTextColor(s.app.ColorTheme.Muted).SetSelectable(false))
	}
}

func (s *LogicDiagnosticsScreen) openSelected() {
	row, _ := s.Table.GetSelection()
	if row < 1 || row > len(s.rows) {
		return
	}
	diagnostic := s.rows[row-1]
	if diagnostic.File == "" {
		return
	}
	var layer logic.Layer
	switch diagnostic.Layer {
	case "builtin":
		layer = logic.LayerBuiltin
	case "personal":
		layer = logic.LayerPersonal
	case "project":
		layer = logic.LayerProject
	default:
		s.app.setError(fmt.Errorf("logic: unknown diagnostic layer %q", diagnostic.Layer))
		return
	}
	line := 1
	position := diagnostic.Position
	if separator := strings.LastIndex(position, ":"); separator >= 0 {
		position = position[separator+1:]
	}
	if parsed, err := strconv.Atoi(position); err == nil && parsed > 0 {
		line = parsed
	}
	if s.app.activeLogicSources != nil {
		s.app.activeLogicSources.recordCurrentNavigation()
	}
	s.Close()
	sources := s.app.activeLogicSources
	if sources == nil {
		sources = s.app.ShowLogicSources()
	}
	if err := sources.openLogicLocationMode(layer, diagnostic.File, line, layer == logic.LayerPersonal); err != nil {
		s.app.setError(err)
	}
}

func (s *LogicDiagnosticsScreen) Close() {
	s.app.activeLogicDiagnostics = nil
	s.app.Pages.RemovePage("logic-diagnostics")
	if s.app.activeLogicSources != nil {
		s.app.Pages.SwitchToPage("logic")
		s.app.Application.SetFocus(s.app.activeLogicSources.List)
		return
	}
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}
