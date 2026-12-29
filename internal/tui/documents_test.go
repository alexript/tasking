package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestDocumentsListAndMarkdownViewer(t *testing.T) {
	app, task := newTestApp(t)
	first, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: task.ID, Title: "Research 🚀", Content: "# Findings\n\nUnicode 世界"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: task.ID, Title: "Specification", Content: "Second document"}); err != nil {
		t.Fatal(err)
	}
	screen := app.ShowDocuments(task.ID)
	if screen.List.GetItemCount() != 2 || !strings.Contains(screen.Preview.GetText(true), "Unicode 世界") {
		t.Fatalf("documents = %d, preview = %q", screen.List.GetItemCount(), screen.Preview.GetText(true))
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(120, 40)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(simulation)
	simulation.Show()
	content := simulationText(simulation, 120, 40)
	for _, wanted := range []string{"Linked documents", "Research 🚀", "Specification", "Findings"} {
		if !strings.Contains(content, wanted) {
			t.Fatalf("document screen does not contain %q:\n%s", wanted, content)
		}
	}
	viewer := screen.OpenSelected()
	if viewer == nil || !strings.Contains(viewer.GetText(true), "Unicode 世界") || !strings.Contains(viewer.GetTitle(), "Research 🚀") {
		t.Fatalf("viewer = %#v", viewer)
	}
	title := "Externally updated"
	body := "External **Markdown**"
	updated, err := app.Service.UpdateDocument(t.Context(), first.ID, service.DocumentUpdateInput{Title: &title, Content: &body})
	if err != nil {
		t.Fatal(err)
	}
	version, _ := storage.FileVersion(storage.DocumentPath(app.Service.Root(), first.ID))
	app.queueUpdate = func(update func()) { update() }
	app.handleExternal(storage.WatchEvent{Path: storage.DocumentPath(app.Service.Root(), first.ID), Document: updated, Version: version})
	if !strings.Contains(viewer.GetText(true), "External") || !strings.Contains(viewer.GetText(true), "Markdown") || !strings.Contains(viewer.GetTitle(), title) {
		t.Fatalf("updated viewer = %q, title = %q", viewer.GetText(true), viewer.GetTitle())
	}
	app.closeDocument()
	if err := app.Service.DeleteDocument(t.Context(), first.ID); err != nil {
		t.Fatal(err)
	}
	screen.Refresh()
	if screen.List.GetItemCount() != 1 {
		t.Fatalf("documents after delete = %d", screen.List.GetItemCount())
	}
	screen.Close()
}

func TestDocumentsMarkdownWrapsAtPaneWidth(t *testing.T) {
	app, task := newTestApp(t)
	content := "## Structure and navigation\n\n" +
		"| Section | Purpose |\n| --- | --- |\n| Verify | Verify code rendering |\n\n" +
		"A reasonably long paragraph of text that should wrap near the pane width and not at fifteen columns.\n"
	if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: task.ID, Title: "Guide", Content: content}); err != nil {
		t.Fatal(err)
	}
	screen := app.ShowDocuments(task.ID)
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	draw := func(width, height int) string {
		t.Helper()
		simulation.SetSize(width, height)
		app.Layout().SetRect(0, 0, width, height)
		app.Layout().Draw(simulation)
		simulation.Show()
		return simulationText(simulation, width, height)
	}
	draw(120, 40)
	preview := screen.Preview.GetText(true)
	if !strings.Contains(preview, "Verify code rendering") {
		t.Fatalf("preview table cell truncated at 120x40:\n%s", preview)
	}
	viewer := screen.OpenSelected()
	if viewer == nil {
		t.Fatal("no viewer")
	}
	wide := draw(120, 40)
	if !strings.Contains(wide, "Verify code rendering") || !strings.Contains(wide, "Structure and navigation") {
		t.Fatalf("viewer hard-wrapped at 120x40:\n%s", wide)
	}
	narrow := draw(80, 24)
	if !strings.Contains(narrow, "Verify code rendering") {
		t.Fatalf("viewer did not re-render at 80x24:\n%s", narrow)
	}
	app.closeDocument()
	screen.Close()
}

func TestDocumentsEmptyState(t *testing.T) {
	app, task := newTestApp(t)
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'o', tcell.ModNone))
	screen := app.activeDocuments
	if screen == nil || screen.entityID != task.ID {
		t.Fatal("o did not open linked documents")
	}
	if got := screen.Preview.GetText(true); got != "No linked documents" {
		t.Fatalf("empty state = %q", got)
	}
	if viewer := screen.OpenSelected(); viewer != nil {
		t.Fatal("empty list opened a document")
	}
	screen.Close()
}

func TestDocumentsTabFocusesPreviewAndScrolls(t *testing.T) {
	app, task := newTestApp(t)
	content := "# Long document\n\n" + strings.Repeat("Paragraph line with enough words to fill and scroll the preview pane.\n", 40)
	if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: task.ID, Title: "Long", Content: content}); err != nil {
		t.Fatal(err)
	}
	screen := app.ShowDocuments(task.ID)
	if focus := app.Application.GetFocus(); focus != screen.List {
		t.Fatalf("documents opened with focus = %T", focus)
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	draw := func(width, height int) string {
		t.Helper()
		simulation.SetSize(width, height)
		app.Layout().SetRect(0, 0, width, height)
		app.Layout().Draw(simulation)
		simulation.Show()
		return simulationText(simulation, width, height)
	}
	draw(120, 40)
	capture := screen.Layout.GetInputCapture()
	if capture == nil {
		t.Fatal("documents layout has no input capture")
	}
	if event := capture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)); event != nil {
		t.Fatal("Tab was not consumed by the documents layout")
	}
	if focus := app.Application.GetFocus(); focus != screen.Preview.TextView {
		t.Fatalf("Tab did not focus the preview: %T", focus)
	}
	screen.Preview.TextView.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), nil)
	screen.Preview.TextView.InputHandler()(tcell.NewEventKey(tcell.KeyPgDn, 0, tcell.ModNone), nil)
	if row, _ := screen.Preview.TextView.GetScrollOffset(); row <= 0 {
		t.Fatalf("focused preview did not scroll: row %d", row)
	}
	if event := capture(tcell.NewEventKey(tcell.KeyBacktab, 0, tcell.ModNone)); event != nil {
		t.Fatal("Backtab was not consumed by the documents layout")
	}
	if focus := app.Application.GetFocus(); focus != screen.List {
		t.Fatalf("Backtab did not return focus to the list: %T", focus)
	}

	for _, size := range [][2]int{{120, 40}, {80, 24}} {
		rendered := draw(size[0], size[1])
		for _, wanted := range []string{
			"Tab " + l10n.Tr("action.focus_preview"),
			"Backtab " + l10n.Tr("action.focus_list"),
			"Enter " + l10n.Tr("action.open"),
			"Esc " + l10n.Tr("action.close"),
		} {
			if !strings.Contains(rendered, wanted) {
				t.Fatalf("documents screen at %dx%d misses hint %q:\n%s", size[0], size[1], wanted, rendered)
			}
		}
	}
	if event := capture(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)); event != nil {
		t.Fatal("Esc was not consumed by the documents layout")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "main" {
		t.Fatalf("Esc did not close the documents screen: page = %q", page)
	}
}

func TestDocumentViewerShowsRealHintsAndKeepsLettersInert(t *testing.T) {
	app, task := newTestApp(t)
	if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: task.ID, Title: "Guide", Content: "# Guide\n\nBody"}); err != nil {
		t.Fatal(err)
	}
	screen := app.ShowDocuments(task.ID)
	screen.List.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(tview.Primitive) {})
	if page, _ := app.Pages.GetFrontPage(); page != "document" {
		t.Fatalf("Enter did not open the document: page = %q", page)
	}
	hints := app.Actions.HintsFor(app.frontPage())
	for _, wanted := range []string{
		"Up/Down/PgUp/PgDn/Home/End " + l10n.Tr("action.scroll"),
		"Esc " + l10n.Tr("action.close"),
	} {
		if !strings.Contains(hints, wanted) {
			t.Fatalf("document hints miss %q: %q", wanted, hints)
		}
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)); event == nil {
		t.Fatal("q was consumed on the document page")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "document" {
		t.Fatalf("q disturbed the document page: page = %q", page)
	}
	app.closeDocument()
	if page, _ := app.Pages.GetFrontPage(); page != "documents" {
		t.Fatalf("closeDocument page = %q", page)
	}
	if event := app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'q', tcell.ModNone)); event == nil {
		t.Fatal("q was consumed on the documents page")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "documents" {
		t.Fatalf("q disturbed the documents page: page = %q", page)
	}
	screen.Close()
}

func TestDetailsShowsLinkedDocumentCount(t *testing.T) {
	app, task := newTestApp(t)
	if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: task.ID, Title: "Research", Content: "Body"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: task.ID, Title: "Specification", Content: "Body"}); err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	wanted := l10n.Tr("tui.documents_count") + " 2"
	if details := app.Details.GetText(true); !strings.Contains(details, wanted) {
		t.Fatalf("details = %q, want %q", details, wanted)
	}
	story, _ := app.Service.Get(task.ParentID)
	app.Select(story.ID)
	if details := app.Details.GetText(true); strings.Contains(details, l10n.Tr("tui.documents_count")) {
		t.Fatalf("documents row shown for entity without documents: %q", details)
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	draw := func(width, height int) string {
		t.Helper()
		simulation.SetSize(width, height)
		app.Layout().SetRect(0, 0, width, height)
		app.Layout().Draw(simulation)
		simulation.Show()
		return simulationText(simulation, width, height)
	}
	for _, size := range [][2]int{{120, 40}, {80, 24}} {
		app.Select(task.ID)
		if rendered := draw(size[0], size[1]); !strings.Contains(rendered, wanted) {
			t.Fatalf("screen at %dx%d misses %q:\n%s", size[0], size[1], wanted, rendered)
		}
	}
}

func TestDetailsDocumentCountUsesLocale(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	app, task := newTestApp(t)
	if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: task.ID, Title: "Research", Content: "Body"}); err != nil {
		t.Fatal(err)
	}
	if err := l10n.SetLocale("ru-RU"); err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	if details := app.Details.GetText(true); !strings.Contains(details, "Документы 1") {
		t.Fatalf("ru-RU details = %q, want \"Документы 1\"", details)
	}
}

func TestExternalDocumentWatcherUpdatesDetailsCount(t *testing.T) {
	app, task := newTestApp(t)
	updates := make(chan func(), 64)
	app.queueUpdate = func(update func()) { updates <- update }
	watcher, err := storage.WatchProject(t.Context(), app.Service.Root(), 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		app.consumeWatcher(watcher)
		close(done)
	}()
	defer func() {
		if err := watcher.Close(); err != nil {
			t.Fatal(err)
		}
		for {
			select {
			case update := <-updates:
				update()
			case <-done:
				return
			}
		}
	}()
	external, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	document, err := external.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: task.ID, Title: "External doc", Content: "Body"})
	if err != nil {
		t.Fatal(err)
	}
	// Details is only touched from the test goroutine: pending watcher
	// updates are drained before every read, so -race stays clean.
	readDetails := func() string {
		t.Helper()
		for {
			select {
			case update := <-updates:
				update()
			default:
				return app.Details.GetText(true)
			}
		}
	}
	waitDetails := func(contains string, present bool, message string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			details := readDetails()
			if strings.Contains(details, contains) == present {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("%s: details = %q", message, readDetails())
	}
	waitDetails(l10n.Tr("tui.documents_count")+" 1", true, "external create did not update details")
	if err := external.DeleteDocument(t.Context(), document.ID); err != nil {
		t.Fatal(err)
	}
	waitDetails(l10n.Tr("tui.documents_count"), false, "external delete did not update details")
}
