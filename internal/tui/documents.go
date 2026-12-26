package tui

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionDocuments ActionID = "document.list"

type DocumentsScreen struct {
	app          *App
	entityID     domain.ID
	Layout       *tview.Flex
	List         *tview.List
	Preview      *detailsPanel
	Footer       *tview.TextView
	ids          []domain.DocumentID
	previewIndex int
}

func (a *App) registerDocumentsAction() {
	if err := a.Actions.Register(Action{ID: ActionDocuments, Label: l10n.Tr("action.documents"), Keys: []KeyBinding{runeBinding('o')}, Run: func() {
		if a.selected != "" {
			a.ShowDocuments(a.selected)
		}
	}}); err != nil {
		panic(err)
	}
}

func (a *App) ShowDocuments(entityID domain.ID) *DocumentsScreen {
	screen := &DocumentsScreen{
		app: a, entityID: entityID, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		List: tview.NewList(), Preview: &detailsPanel{TextView: tview.NewTextView()}, Footer: tview.NewTextView(),
	}
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.documents")))
	screen.Preview.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.preview")))
	screen.Preview.SetWrap(true)
	screen.Preview.SetDynamicColors(true)
	screen.Preview.onResize = func() { screen.previewAt(screen.previewIndex) }
	screen.Footer.SetText(l10n.Tr("tui.enter_open_esc_close"))
	body := tview.NewFlex().AddItem(screen.List, 0, 1, true).AddItem(screen.Preview, 0, 2, false)
	screen.Layout.AddItem(body, 0, 1, true).AddItem(screen.Footer, 1, 0, false)
	screen.List.SetChangedFunc(func(index int, _, _ string, _ rune) { screen.previewAt(index) })
	screen.List.SetSelectedFunc(func(index int, _, _ string, _ rune) { screen.OpenAt(index) })
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		return event
	})
	screen.Refresh()
	a.activeDocuments = screen
	a.Pages.AddAndSwitchToPage("documents", screen.Layout, true)
	a.Application.SetFocus(screen.List)
	return screen
}

func (s *DocumentsScreen) Refresh() {
	s.ids = nil
	s.List.Clear()
	documents := s.app.Service.ListDocuments(s.entityID)
	for _, document := range documents {
		s.ids = append(s.ids, document.ID)
		s.List.AddItem(tview.Escape(document.Title), string(document.ID), 0, nil)
	}
	if len(s.ids) == 0 {
		s.Preview.SetText(l10n.Tr("tui.no_documents"))
		return
	}
	s.List.SetCurrentItem(0)
	s.previewAt(0)
}

// previewAt renders the document at the given list index. Selection callbacks
// fire before tview moves the current item, so they must pass the index
// explicitly instead of reading GetCurrentItem.
func (s *DocumentsScreen) previewAt(index int) {
	s.previewIndex = index
	if index < 0 || index >= len(s.ids) {
		s.Preview.SetText(l10n.Tr("tui.no_documents"))
		return
	}
	document, err := s.app.Service.GetDocument(s.ids[index])
	if err != nil {
		s.app.setError(err)
		return
	}
	s.Preview.SetText(renderMarkdown(document.Content, textViewWidth(s.Preview.TextView), s.app.ColorTheme))
}

// OpenSelected opens the highlighted document.
func (s *DocumentsScreen) OpenSelected() *detailsPanel {
	return s.OpenAt(s.List.GetCurrentItem())
}

// OpenAt opens the document at the given list index; see previewAt for why
// selection callbacks pass the index explicitly. The viewer re-renders on
// width changes so the first paint is not hard-wrapped at the fresh
// primitive width.
func (s *DocumentsScreen) OpenAt(index int) *detailsPanel {
	if index < 0 || index >= len(s.ids) {
		return nil
	}
	document, err := s.app.Service.GetDocument(s.ids[index])
	if err != nil {
		s.app.setError(err)
		return nil
	}
	view := tview.NewTextView().SetWrap(true).SetDynamicColors(true)
	view.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.document", tview.Escape(document.Title))))
	panel := &detailsPanel{TextView: view}
	panel.onResize = func() {
		view.SetText(renderMarkdown(document.Content, textViewWidth(view), s.app.ColorTheme))
	}
	panel.SetText(renderMarkdown(document.Content, textViewWidth(view), s.app.ColorTheme))
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			s.app.closeDocument()
			return nil
		}
		return event
	})
	s.app.activeDocument = panel
	s.app.activeDocumentID = document.ID
	s.app.Pages.AddAndSwitchToPage("document", panel, true)
	s.app.Application.SetFocus(view)
	return panel
}

func (a *App) closeDocument() {
	a.activeDocument = nil
	a.activeDocumentID = ""
	a.Pages.RemovePage("document")
	a.Pages.SwitchToPage("documents")
	if a.activeDocuments != nil {
		a.Application.SetFocus(a.activeDocuments.List)
	}
}

func (s *DocumentsScreen) Close() {
	s.app.activeDocuments = nil
	s.app.Pages.RemovePage("documents")
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}
