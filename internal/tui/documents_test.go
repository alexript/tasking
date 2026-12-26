package tui

import (
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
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
