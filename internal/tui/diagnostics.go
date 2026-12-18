package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/gitcommit"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionDiagnostics ActionID = "diagnostics.open"

type DiagnosticsScreen struct {
	app           *App
	Layout        *tview.Flex
	Table         *tview.Table
	Configuration *tview.TextView
	issues        []storage.Issue
}

func (a *App) registerDiagnosticsAction() {
	if err := a.Actions.Register(Action{
		ID: ActionDiagnostics, Label: l10n.Tr("action.diagnostics"), Keys: []KeyBinding{runeBinding('v')}, Run: func() { a.ShowDiagnostics() },
	}); err != nil {
		panic(err)
	}
}

func (a *App) ShowDiagnostics() *DiagnosticsScreen {
	screen := &DiagnosticsScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow), Table: tview.NewTable(), Configuration: tview.NewTextView(),
	}
	screen.Configuration.SetBorder(true).SetTitle(l10n.Tr("tui.git_diagnostics"))
	screen.Table.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDiagnostics), l10n.Tr("tui.storage_diagnostics")))
	screen.Table.SetFixed(1, 0).SetSelectable(true, false)
	screen.Layout.AddItem(screen.Configuration, 9, 0, false).
		AddItem(screen.Table, 0, 1, true).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.diagnostics_footer")), 1, 0, false)
	screen.Layout.SetInputCapture(screen.handleInput)
	a.activeDiagnostics = screen
	screen.Refresh()
	a.Pages.AddAndSwitchToPage("diagnostics", screen.Layout, true)
	a.Application.SetFocus(screen.Table)
	return screen
}

func (s *DiagnosticsScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyEscape {
		s.Close()
		return nil
	}
	if event.Key() == tcell.KeyRune && event.Rune() == 'r' {
		s.Refresh()
		return nil
	}
	return event
}

func (s *DiagnosticsScreen) Refresh() {
	s.refreshConfiguration()
	issues, err := s.app.Service.Validate()
	if err != nil {
		s.app.setError(err)
		return
	}
	s.issues = issues
	if compatibility := s.app.Service.StorageCompatibility(); compatibility != nil {
		issues = append(issues, storage.Issue{Code: "incompatible", Message: compatibility.Error()})
	}
	s.Table.Clear()
	for column, title := range []string{l10n.Tr("tui.code"), l10n.Tr("tui.entity_id"), l10n.Tr("tui.path"), l10n.Tr("tui.message")} {
		s.Table.SetCell(0, column, tview.NewTableCell(title).SetTextColor(s.app.ColorTheme.Highlight).SetSelectable(false))
	}
	if len(issues) == 0 {
		s.Table.SetCell(1, 0, tview.NewTableCell(l10n.Tr("tui.storage_valid")).SetSelectable(false))
		return
	}
	for row, issue := range issues {
		s.Table.SetCellSimple(row+1, 0, issue.Code)
		s.Table.SetCellSimple(row+1, 1, issue.EntityID)
		s.Table.SetCellSimple(row+1, 2, issue.Path)
		s.Table.SetCellSimple(row+1, 3, issue.Message)
	}
}

func (s *DiagnosticsScreen) refreshConfiguration() {
	keys := []string{
		"git.auto_commit.enabled",
		"git.auto_commit.author.name",
		"git.auto_commit.author.email",
		"git.auto_commit.committer.name",
		"git.auto_commit.committer.email",
		"git.auto_commit.templates",
	}
	var text strings.Builder
	for _, key := range keys {
		value, _ := s.app.Config.Value(key)
		fmt.Fprintf(&text, "%s = %v (%s)\n", key, value, s.app.Config.Source(key))
	}
	pending, err := gitcommit.NewJournal(s.app.Service.Root()).Pending()
	if err != nil {
		fmt.Fprintf(&text, "git journal: %v\n", err)
	} else {
		for _, entry := range pending {
			fmt.Fprintf(&text, "%s: %s %s (%s)\n", entry.OperationID, entry.Status, entry.ChangeSet.Operation, entry.ResourceDigest)
		}
	}
	s.Configuration.SetText(text.String())
}

func (s *DiagnosticsScreen) Close() {
	s.app.activeDiagnostics = nil
	s.app.Pages.RemovePage("diagnostics")
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}
