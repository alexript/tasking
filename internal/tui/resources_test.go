package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
)

func seedPersona(t *testing.T, app *App, path, content string) {
	t.Helper()
	if err := app.Service.WriteUXResources(t.Context(), []service.UXResourceInput{{Path: path, Content: []byte(content)}}); err != nil {
		t.Fatal(err)
	}
}

func drawResourceScreen(t *testing.T, app *App) string {
	t.Helper()
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { simulation.Fini() })
	simulation.SetSize(120, 40)
	app.Layout().SetRect(0, 0, 120, 40)
	app.Layout().Draw(simulation)
	simulation.Show()
	return simulationText(simulation, 120, 40)
}

func TestResourceEditorSaveAndConflictActions(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, "id: newcomer\nversion: 1\nname: Newcomer\n")

	editor, err := app.ShowResourceEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	content := drawResourceScreen(t, app)
	if !strings.Contains(content, path) {
		t.Fatalf("editor screen does not show resource path:\n%s", content)
	}

	editor.Editor.SetText("id: newcomer\nversion: 1\nname: Updated\n", true)
	if !editor.dirty {
		t.Fatal("editing did not mark the editor dirty")
	}
	editor.save()
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil || string(data) != "id: newcomer\nversion: 1\nname: Updated\n" {
		t.Fatalf("saved resource = %q, %v", data, err)
	}
	if editor.dirty || editor.creating {
		t.Fatal("save did not clear dirty state")
	}

	if err := os.WriteFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)), []byte("id: newcomer\nversion: 1\nname: External\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	editor.Editor.SetText("id: newcomer\nversion: 1\nname: Local\n", true)
	editor.save()
	if editor.conflict == nil {
		t.Fatal("stale save did not surface a version conflict")
	}
	content = drawResourceScreen(t, app)
	if !strings.Contains(content, "name: External") || !strings.Contains(content, "name: Local") {
		t.Fatalf("conflict view does not show both versions:\n%s", content)
	}

	editor.reloadExternal()
	if editor.conflict != nil || editor.dirty {
		t.Fatal("reload did not return to the editor")
	}
	if got := editor.text(); got != "id: newcomer\nversion: 1\nname: External\n" {
		t.Fatalf("reloaded buffer = %q", got)
	}

	if err := os.WriteFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)), []byte("id: newcomer\nversion: 1\nname: External again\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	editor.Editor.SetText("id: newcomer\nversion: 1\nname: Local\n", true)
	editor.save()
	if editor.conflict == nil {
		t.Fatal("second stale save did not surface a version conflict")
	}
	editor.overwriteExternal()
	data, err = os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil || string(data) != "id: newcomer\nversion: 1\nname: Local\n" {
		t.Fatalf("overwritten resource = %q, %v", data, err)
	}
	if editor.conflict != nil || editor.dirty {
		t.Fatal("overwrite did not return to a clean editor")
	}
}

func TestResourceEditorCloseConfirmation(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, "id: newcomer\nversion: 1\nname: Newcomer\n")
	editor, err := app.ShowResourceEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	editor.Editor.SetText("id: newcomer\nversion: 1\nname: Draft\n", true)

	editor.requestClose()
	if !app.Pages.HasPage("resource-confirm") {
		t.Fatal("closing a dirty editor did not ask for confirmation")
	}
	editor.finishClose(false)
	if app.Pages.HasPage("resource-confirm") || app.activeResource != editor {
		t.Fatal("cancelling close did not return to the editor")
	}

	editor.requestClose()
	editor.finishClose(true)
	if app.activeResource != nil || app.Pages.HasPage("resource") {
		t.Fatal("confirmed close did not close the editor")
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil || string(data) != "id: newcomer\nversion: 1\nname: Newcomer\n" {
		t.Fatalf("resource changed without saving: %q, %v", data, err)
	}
}

func TestResourceEditorEscClosesCleanEditor(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, "id: newcomer\nversion: 1\nname: Newcomer\n")
	editor, err := app.ShowResourceEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	editor.Editor.SetText("id: newcomer\nversion: 1\nname: Newcomer\n", true)
	if editor.dirty {
		t.Fatal("rewriting identical content marked the editor dirty")
	}
	editor.requestClose()
	if app.activeResource != nil || app.Pages.HasPage("resource-confirm") {
		t.Fatal("clean editor close asked for confirmation")
	}
}

func TestResourceCreatePersonaSavesTemplate(t *testing.T) {
	app, _ := newTestApp(t)
	editor, err := app.ShowResourceCreate(ux.ResourcePersona)
	if err != nil {
		t.Fatal(err)
	}
	if !editor.creating || !editor.dirty {
		t.Fatalf("create editor state = creating %v, dirty %v", editor.creating, editor.dirty)
	}
	if _, ok := ux.ResourceKindForPath(editor.path); !ok {
		t.Fatalf("created resource path %q is not managed", editor.path)
	}
	editor.save()
	personas, err := ux.LoadPersonas(app.Service.Root())
	if err != nil || len(personas) != 1 || personas[0].Version != 1 {
		t.Fatalf("created personas = %#v, %v", personas, err)
	}
	if personas[0].ID != strings.TrimSuffix(filepath.Base(editor.path), ".yaml") {
		t.Fatalf("persona id %q does not match path %q", personas[0].ID, editor.path)
	}
	if editor.creating || editor.dirty {
		t.Fatal("creation did not finalize after save")
	}
	if _, err := app.ShowResourceCreate(ux.ResourceBaseline); err == nil {
		t.Fatal("baseline creation was accepted")
	}
}

func TestResourceDuplicateThroughEditor(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, "id: newcomer\nversion: 1\nname: Newcomer\n")
	editor, err := app.ShowResourceEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	editor.Editor.SetText("id: newcomer\nversion: 1\nname: Draft\n", true)
	editor.duplicate()
	if editor.path != path || !editor.dirty {
		t.Fatal("duplicate with unsaved changes did not stay on the original editor")
	}

	editor.save()
	editor.duplicate()
	if app.activeResource == editor {
		t.Fatal("duplicate did not open the copy in the editor")
	}
	if app.activeResource.path != ".tasking/ux/personas/newcomer-copy.yaml" {
		t.Fatalf("duplicate path = %q", app.activeResource.path)
	}
	app.activeResource.save()
	personas, err := ux.LoadPersonas(app.Service.Root())
	if err != nil || len(personas) != 2 {
		t.Fatalf("personas after duplicate = %#v, %v", personas, err)
	}
	if personas[1].ID != "newcomer-copy" || personas[1].Version != 1 || personas[1].Name != "Draft (copy)" {
		t.Fatalf("duplicated persona = %#v", personas[1])
	}
}

func TestResourceArchiveRequiresConfirmationAndSessionWarning(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, "id: newcomer\nversion: 1\nname: Newcomer\n")
	editor, err := app.ShowResourceEditor(path)
	if err != nil {
		t.Fatal(err)
	}

	uxSessionState.Lock()
	uxSessionState.active = true
	uxSessionState.Unlock()
	t.Cleanup(func() {
		uxSessionState.Lock()
		uxSessionState.active = false
		uxSessionState.Unlock()
	})

	editor.requestArchive()
	if !app.Pages.HasPage("resource-confirm") {
		t.Fatal("archive did not ask for confirmation")
	}
	if editor.confirmText == l10n.Tr("tui.resource_archive_confirm", editor.path) {
		t.Fatalf("active UX session did not switch to the session-safe confirmation: %q", editor.confirmText)
	}
	editor.finishArchive(false)
	if _, err := os.Stat(filepath.Join(app.Service.Root(), filepath.FromSlash(path))); err != nil {
		t.Fatalf("cancelled archive removed the resource: %v", err)
	}

	editor.finishArchive(true)
	if app.activeResource != nil {
		t.Fatal("archive did not close the editor")
	}
	if _, err := os.Stat(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.UXDirName, "archive", storage.PersonasDirName, "newcomer.yaml")); err != nil {
		t.Fatalf("archived resource missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(app.Service.Root(), filepath.FromSlash(path))); !os.IsNotExist(err) {
		t.Fatalf("original still present after archive: %v", err)
	}
}

func TestResourceEditorInvalidYAMLBlocksSave(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".tasking/ux/personas/newcomer.yaml"
	seedPersona(t, app, path, "id: newcomer\nversion: 1\nname: Newcomer\n")
	editor, err := app.ShowResourceEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	versionBefore, _ := storage.FileVersion(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))

	editor.Editor.SetText("id: newcomer\nversion: 5\nname: Broken\nbroken: true\n", true)
	editor.save()
	if !editor.issuesShown || len(editor.currentIssues) != 2 {
		t.Fatalf("issues panel = shown %v, issues %#v", editor.issuesShown, editor.currentIssues)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil || string(data) != "id: newcomer\nversion: 1\nname: Newcomer\n" {
		t.Fatalf("invalid save changed the resource: %q, %v", data, err)
	}
	versionAfter, _ := storage.FileVersion(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if versionBefore != versionAfter {
		t.Fatal("rejected save changed the resource version")
	}

	editor.jumpToIssue(0)
	fromRow, _, toRow, _ := editor.Editor.GetCursor()
	if fromRow != 3 || toRow != 3 {
		t.Fatalf("jump cursor rows = %d..%d, want 3", fromRow, toRow)
	}
	selection, _, _ := editor.Editor.GetSelection()
	if !strings.Contains(selection, "broken") {
		t.Fatalf("jump selection = %q", selection)
	}
	if app.activeResource != editor {
		t.Fatal("jump did not return focus to the editor")
	}

	editor.jumpToIssue(1)
	fromRow, _, toRow, _ = editor.Editor.GetCursor()
	if fromRow != 1 || toRow != 1 {
		t.Fatalf("semantic jump cursor rows = %d..%d, want 1", fromRow, toRow)
	}
	selection, _, _ = editor.Editor.GetSelection()
	if !strings.Contains(selection, "version") {
		t.Fatalf("semantic jump selection = %q", selection)
	}

	editor.Editor.SetText("id: newcomer\nversion: 1\nname: Fixed\n", true)
	editor.save()
	if editor.issuesShown || editor.dirty {
		t.Fatal("successful save did not clear the issues panel")
	}
	data, err = os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil || string(data) != "id: newcomer\nversion: 1\nname: Fixed\n" {
		t.Fatalf("fixed resource = %q, %v", data, err)
	}
}

func TestResourceEditorMissingResourceFails(t *testing.T) {
	app, _ := newTestApp(t)
	if _, err := app.ShowResourceEditor(".tasking/ux/personas/missing.yaml"); err == nil {
		t.Fatal("missing resource editor was opened")
	}
}

func TestDiffLinesMarksChangedRegions(t *testing.T) {
	local := "a\nb\nc\n"
	external := "a\nx\nc\n"
	diff := diffLines(strings.SplitAfter(local, "\n"), strings.SplitAfter(external, "\n"))
	if !strings.Contains(diff, "- b") || !strings.Contains(diff, "+ x") || !strings.Contains(diff, "  c") {
		t.Fatalf("diff = %q", diff)
	}
}

func TestResourceEditorSecretWarningsDoNotBlockSave(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".agents/skills/ux-researcher/notes.md"
	seedPersona(t, app, path, "# notes\n")

	editor, err := app.ShowResourceEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	drawResourceScreen(t, app)

	editor.Editor.SetText("# notes\napi_key = 0123456789abcdef\n", true)
	editor.save()
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil || string(data) != "# notes\napi_key = 0123456789abcdef\n" {
		t.Fatalf("saved resource = %q, %v", data, err)
	}
	if editor.dirty {
		t.Fatal("save did not clear dirty state")
	}
	content := drawResourceScreen(t, app)
	if !strings.Contains(content, "possible secret") {
		t.Fatalf("warnings are not shown:\n%s", content)
	}
	if !strings.Contains(content, l10n.Tr("tui.resource_saved_warnings")) {
		t.Fatalf("status does not report warnings:\n%s", content)
	}
}

func TestResourceEditorPreviewAndSaveConfirm(t *testing.T) {
	app, _ := newTestApp(t)
	path := ".agents/skills/ux-researcher/loop.md"
	content := "# Session loop\n\nStart, act, observe, finish.\n"
	seedPersona(t, app, path, content)
	editor, err := app.ShowResourceEditor(path)
	if err != nil {
		t.Fatal(err)
	}

	editor.showPreview()
	if editor.preview == nil {
		t.Fatal("preview did not open")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "resource-preview" {
		t.Fatalf("front page = %s", page)
	}
	if !strings.Contains(editor.preview.GetText(true), "Session loop") {
		t.Fatalf("preview = %q", editor.preview.GetText(true))
	}
	drawn := drawResourceScreen(t, app)
	if !strings.Contains(drawn, "Markdown preview") {
		t.Fatalf("preview screen is not rendered:\n%s", drawn)
	}
	if !strings.Contains(drawn, "Start, act, observe, finish.") {
		t.Fatalf("preview wraps the text:\n%s", drawn)
	}
	editor.closePreview()
	if editor.preview != nil {
		t.Fatal("preview did not close")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "resource" {
		t.Fatalf("front page after preview = %s", page)
	}

	editor.Editor.SetText("# Session loop\n\nStart, act, observe, finish. 世界 🚀\n", true)
	if !editor.dirty {
		t.Fatal("unicode multiline edit did not mark dirty")
	}
	editor.showSaveConfirm()
	if editor.confirmPanes == nil {
		t.Fatal("save confirm did not open")
	}
	if page, _ := app.Pages.GetFrontPage(); page != "resource-save" {
		t.Fatalf("front page = %s", page)
	}
	drawn = drawResourceScreen(t, app)
	for _, wanted := range []string{"Confirm changes before saving", "Saved version", "Current changes", "世"} {
		if !strings.Contains(drawn, wanted) {
			t.Fatalf("confirm screen misses %q:\n%s", wanted, drawn)
		}
	}
	editor.hideSaveConfirm()
	editor.revertChanges()
	if editor.text() != content || editor.dirty {
		t.Fatalf("revert failed: %q, dirty=%v", editor.text(), editor.dirty)
	}
	if page, _ := app.Pages.GetFrontPage(); page != "resource" {
		t.Fatalf("front page after revert = %s", page)
	}

	updated := "# Session loop\n\nStart, act, observe, finish. Updated 世界.\n"
	editor.Editor.SetText(updated, true)
	editor.showSaveConfirm()
	editor.hideSaveConfirm()
	editor.save()
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(path)))
	if err != nil || string(data) != updated {
		t.Fatalf("saved content = %q, %v", data, err)
	}
	if editor.dirty {
		t.Fatal("save left the editor dirty")
	}
	editor.Close()
}

const skillDocument = "---\nname: ux-researcher\ndescription: Research the TUI\n---\n\n# Skill\n\nSee [guide](guide.md).\n"

func TestResourceEditorSkillValidationAndSmoke(t *testing.T) {
	app, _ := newTestApp(t)
	skillPath := ".agents/skills/ux-researcher/SKILL.md"
	seedPersona(t, app, skillPath, skillDocument)

	editor, err := app.ShowResourceEditor(skillPath)
	if err != nil {
		t.Fatal(err)
	}

	editor.save()
	if editor.dirty {
		t.Fatal("clean save left the editor dirty")
	}
	if len(editor.currentIssues) != 1 || editor.currentIssues[0].Field != "link" || editor.currentIssues[0].Blocking() {
		t.Fatalf("issues = %#v", editor.currentIssues)
	}
	if drawn := drawResourceScreen(t, app); !strings.Contains(drawn, "guide.md") {
		t.Fatalf("issues panel does not show the broken link:\n%s", drawn)
	}
	if !strings.Contains(app.Status.GetText(false), "warnings") {
		t.Fatalf("status = %q", app.Status.GetText(false))
	}

	editor.Editor.SetText("", true)
	editor.save()
	if len(editor.currentIssues) != 1 || editor.currentIssues[0].Message != "skill instructions are empty" || !editor.currentIssues[0].Blocking() {
		t.Fatalf("issues = %#v", editor.currentIssues)
	}
	if !editor.dirty {
		t.Fatal("rejected save cleared the dirty state")
	}

	seedPersona(t, app, ".agents/skills/ux-researcher/guide.md", "# guide\n")
	editor.Editor.SetText(skillDocument, true)
	editor.save()
	if editor.dirty || len(editor.currentIssues) != 0 {
		t.Fatalf("fixed save: dirty=%v issues=%#v", editor.dirty, editor.currentIssues)
	}
	status := app.Status.GetText(false)
	if strings.Contains(status, "Error") || !strings.Contains(status, "ux-researcher") {
		t.Fatalf("skill smoke status = %q", status)
	}
	if data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(skillPath))); err != nil || string(data) != skillDocument {
		t.Fatalf("saved skill = %q, %v", data, err)
	}
	editor.Close()
}

func TestResourceEditorSkillFileWithoutSkillDocument(t *testing.T) {
	app, _ := newTestApp(t)
	editor, err := app.ShowResourceCreate(ux.ResourceSkill)
	if err != nil {
		t.Fatal(err)
	}
	editor.save()
	if editor.dirty {
		t.Fatal("save left the editor dirty")
	}
	if len(editor.currentIssues) != 1 || !strings.Contains(editor.currentIssues[0].Message, "has no SKILL.md") || editor.currentIssues[0].Blocking() {
		t.Fatalf("issues = %#v", editor.currentIssues)
	}
	data, err := os.ReadFile(filepath.Join(app.Service.Root(), filepath.FromSlash(editor.path)))
	if err != nil || len(data) == 0 {
		t.Fatalf("skill file was not saved: %q, %v", data, err)
	}
	editor.Close()
}
