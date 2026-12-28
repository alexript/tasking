package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionReady ActionID = "work.ready"

type ReadyScreen struct {
	app         *App
	Layout      *tview.Flex
	Table       *readyTable
	Details     *detailsPanel
	Footer      *tview.TextView
	entities    []*domain.Entity
	selectedRow int
}

func (a *App) registerReadyAction() {
	if err := a.Actions.Register(Action{ID: ActionReady, Label: l10n.Tr("action.ready"), Keys: []KeyBinding{runeBinding('r')}, Run: func() { a.ShowReady() }}); err != nil {
		panic(err)
	}
}

func (a *App) ShowReady() *ReadyScreen {
	screen := &ReadyScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Table: &readyTable{MouseTable: NewMouseTable(), app: a}, Details: &detailsPanel{TextView: tview.NewTextView()}, Footer: tview.NewTextView(),
	}
	screen.Table.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionReady), l10n.Tr("tui.ready_work")))
	screen.Table.SetSelectable(true, false).SetFixed(1, 0)
	screen.Table.SetSelectionChangedFunc(func(row, _ int) {
		screen.selectedRow = row
		screen.preview(row)
	})
	screen.Details.onResize = func() { screen.renderSelectedPreview() }
	screen.Table.SetSelectedFunc(func(row, _ int) { screen.OpenRow(row) })
	screen.Table.SetMouseActivateFunc(func(row, _ int) { screen.OpenRow(row) })
	screen.Details.SetBorder(true).SetTitle(a.symbolTitle(kindIcons[domain.KindStory], l10n.Tr("tui.details")))
	screen.Details.SetWrap(true).SetDynamicColors(true)
	screen.Details.scrollbars = func() bool { return a.Config.Bool("scrollbars") }
	screen.Footer.SetText(l10n.Tr("tui.enter_open_esc_close"))
	body := tview.NewFlex().AddItem(screen.Table, 0, 2, true).AddItem(screen.Details, 0, 1, false)
	screen.Layout.AddItem(body, 0, 1, true).AddItem(screen.Footer, 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		if event.Key() == tcell.KeyTab || event.Key() == tcell.KeyBacktab {
			if screen.app.Application.GetFocus() == screen.Table {
				screen.app.Application.SetFocus(screen.Details)
			} else {
				screen.app.Application.SetFocus(screen.Table)
			}
			return nil
		}
		return event
	})
	a.activeReady = screen
	a.Pages.AddAndSwitchToPage("ready", screen.Layout, true)
	a.Application.SetFocus(screen.Table)
	screen.Refresh()
	return screen
}

func (s *ReadyScreen) Refresh() {
	entities, err := s.app.Service.ReadyWork()
	if err != nil {
		s.app.setError(err)
		return
	}
	s.entities = entities
	s.Table.Clear()
	for column, title := range []string{l10n.Tr("tui.kind"), l10n.Tr("tui.title"), l10n.Tr("tui.priority"), l10n.Tr("tui.state"), l10n.Tr("tui.id")} {
		title = strings.TrimSpace(strings.TrimSuffix(title, ":"))
		s.Table.SetCell(0, column, tview.NewTableCell(title).SetTextColor(s.app.ColorTheme.Highlight).SetSelectable(false))
	}
	for index, entity := range entities {
		row := index + 1
		state := domain.EntityState(s.app.Service.Entities(), entity.ID)
		s.Table.SetCellSimple(row, 0, kindLabel(entity.Kind))
		s.Table.SetCell(row, 1, tview.NewTableCell(tview.Escape(entity.Title)))
		s.Table.SetCellSimple(row, 2, fmt.Sprintf("%d", entity.Priority))
		s.Table.SetCellSimple(row, 3, stateLabel(state))
		s.Table.SetCellSimple(row, 4, string(entity.ID))
	}
	if len(entities) == 0 {
		s.Table.SetCell(1, 0, tview.NewTableCell(l10n.Tr("tui.no_ready_candidates")).SetSelectable(false))
		s.Details.SetText(l10n.Tr("tui.no_ready_candidates"))
		return
	}
	s.Table.Select(1, 0)
	s.preview(1)
}

// renderSelectedPreview re-renders the preview for the current selection with
// the details panel's actual width. It is invoked when the panel width changes
// at draw time, before the first draw the width is unknown and the preview is
// re-rendered again once the layout has assigned the panel its size.
func (s *ReadyScreen) renderSelectedPreview() {
	if len(s.entities) == 0 {
		return
	}
	row := s.selectedRow
	if row < 1 {
		row = 1
	}
	s.preview(row)
}

func (s *ReadyScreen) preview(row int) {
	index := row - 1
	if index < 0 || index >= len(s.entities) {
		s.Details.SetText("")
		return
	}
	entity := s.entities[index]
	state := domain.EntityState(s.app.Service.Entities(), entity.ID)
	mode := s.app.Config.String("work.selection_mode")
	group := "all"
	if mode == string(domain.WorkSelectionBugsFirst) {
		group = "task_subtask"
		if entity.Kind == domain.KindBug {
			group = "bug"
		}
	}
	s.Details.SetText(fmt.Sprintf("%s\n\n%s %s\n%s %s\n%s %d\n%s %s\n%s %s\n%s %s\n\n%s",
		tview.Escape(entity.Title), l10n.Tr("tui.id"), entity.ID,
		l10n.Tr("tui.kind"), kindLabel(entity.Kind), l10n.Tr("tui.priority"), entity.Priority,
		l10n.Tr("tui.state"), stateLabel(state), l10n.Tr("tui.work_selection_mode"), mode,
		l10n.Tr("tui.work_selection_group"), group, renderMarkdown(entity.Description, textViewWidth(s.Details.TextView), s.app.ColorTheme)))
}

func (s *ReadyScreen) OpenRow(row int) {
	index := row - 1
	if index < 0 || index >= len(s.entities) {
		return
	}
	id := s.entities[index].ID
	s.Close()
	s.app.Refresh()
	s.app.selectNode(id)
}

func (s *ReadyScreen) Close() {
	s.app.activeReady = nil
	s.app.Pages.RemovePage("ready")
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}
