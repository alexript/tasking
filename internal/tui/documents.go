package tui

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionDocuments ActionID = "document.list"

// Screen binding IDs of the linked-document screens. The screens consume
// these keys through their own input captures; the registry only surfaces
// them in the shared hint bar while the owning page is front.
const (
	ActionDocumentsFocusPreview ActionID = "document.focus.preview"
	ActionDocumentsFocusList    ActionID = "document.focus.list"
	ActionDocumentsOpen         ActionID = "document.open"
	ActionDocumentsScroll       ActionID = "document.scroll"
	ActionDocumentsClose        ActionID = "document.close"
)

type DocumentsScreen struct {
	app          *App
	entityID     domain.ID
	Layout       *tview.Flex
	List         *tview.List
	Preview      *detailsPanel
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
	if err := a.Actions.RegisterScreenBindings(documentsScreenBindings(a)); err != nil {
		panic(err)
	}
}

// documentsScreenBindings describes the keys of the linked-document screens.
// Bindings are scoped by front page; the hint bar is the single source of key
// hints for these pages, so no per-screen footer duplicates it.
func documentsScreenBindings(a *App) []ScreenBinding {
	always := func() bool { return true }
	return []ScreenBinding{
		{ID: ActionDocumentsFocusPreview, Label: l10n.Tr("action.focus_preview"), Keys: []KeyBinding{{Key: tcell.KeyTab}}, Pages: []string{"documents"}, Available: always},
		{ID: ActionDocumentsFocusList, Label: l10n.Tr("action.focus_list"), Keys: []KeyBinding{{Key: tcell.KeyBacktab}}, Pages: []string{"documents"}, Available: always},
		{ID: ActionDocumentsOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"documents"}, Available: always},
		{ID: ActionDocumentsScroll, Label: l10n.Tr("action.scroll"), Keys: []KeyBinding{{Key: tcell.KeyUp}, {Key: tcell.KeyDown}, {Key: tcell.KeyPgUp}, {Key: tcell.KeyPgDn}, {Key: tcell.KeyHome}, {Key: tcell.KeyEnd}}, Pages: []string{"document"}, Available: always},
		{ID: ActionDocumentsClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"documents", "document"}, Available: always},
	}
}

func (a *App) ShowDocuments(entityID domain.ID) *DocumentsScreen {
	screen := &DocumentsScreen{
		app: a, entityID: entityID, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		List: tview.NewList(), Preview: &detailsPanel{TextView: tview.NewTextView()},
	}
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.documents")))
	screen.Preview.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.preview")))
	screen.Preview.SetWrap(true)
	screen.Preview.SetDynamicColors(true)
	screen.Preview.onResize = func() { screen.previewAt(screen.previewIndex) }
	body := tview.NewFlex().AddItem(screen.List, 0, 1, true).AddItem(screen.Preview, 0, 2, false)
	screen.Layout.AddItem(body, 0, 1, true)
	screen.List.SetChangedFunc(func(index int, _, _ string, _ rune) { screen.previewAt(index) })
	screen.List.SetSelectedFunc(func(index int, _, _ string, _ rune) { screen.OpenAt(index) })
	// Tab and Backtab are intercepted before the list, which would otherwise
	// spend them on item movement, so they toggle the focus between the list
	// and the preview pane instead.
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			screen.Close()
			return nil
		case tcell.KeyTab, tcell.KeyBacktab:
			if screen.app.Application.GetFocus() == screen.Preview.TextView {
				screen.app.Application.SetFocus(screen.List)
			} else {
				screen.app.Application.SetFocus(screen.Preview.TextView)
			}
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
