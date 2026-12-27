package tui

import (
	"context"
	"errors"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestUXDriverKeyboardCreatesEntity(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	if driver.App.activeForm == nil {
		t.Fatal("Insert did not open the entity form")
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Задача 🚀 世界"}})
	for range 4 {
		performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Enter"}})

	if driver.App.activeForm != nil {
		t.Fatal("keyboard Save left the entity form open")
	}
	entities := driver.App.Service.Entities()
	if len(entities) != 3 {
		t.Fatalf("entity count = %d, want 3", len(entities))
	}
	var created *domain.Entity
	for _, entity := range entities {
		if entity.Kind == domain.KindTask {
			created = entity
		}
	}
	if created == nil || created.Title != "Задача 🚀 世界" {
		t.Fatalf("created entity = %#v", created)
	}
	storyID, _ := driver.App.UXEntityID("story")
	if created.ParentID != storyID {
		t.Fatalf("created parent = %s, want %s", created.ParentID, storyID)
	}
}

func TestUXDriverMouseControlClickAndResize(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Mouse created"}})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.save", Button: "left"}})
	if len(driver.App.Service.Entities()) != 3 || driver.App.activeForm != nil {
		t.Fatal("mouse click on entity-form.save did not create the entity")
	}

	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "main.entities"}})
	if driver.App.Application.GetFocus() != driver.App.Tree.TreeView {
		t.Fatalf("mouse focus = %T, want tree", driver.App.Application.GetFocus())
	}
	redrawn := make(chan struct{})
	go func() {
		driver.App.Application.QueueUpdateDraw(func() {})
		close(redrawn)
	}()
	performUXAction(t, driver, ctx, ux.Action{Resize: &ux.ResizeAction{Width: 80, Height: 24}})
	select {
	case <-redrawn:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	width, height := driver.Screen.Size()
	if width != 80 || height != 24 {
		t.Fatalf("screen size = %dx%d", width, height)
	}
	_, _, layoutWidth, layoutHeight := driver.App.Layout().GetRect()
	if layoutWidth != 80 || layoutHeight != 24 {
		t.Fatalf("layout size = %dx%d", layoutWidth, layoutHeight)
	}
	if content := simulationText(driver.Screen, 80, 24); !strings.Contains(content, "Mouse created") {
		t.Fatalf("resized screen does not contain created entity:\n%s", content)
	}
}

func TestUXDriverConsecutiveClicksActivateControls(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "First click"}})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.save"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Second click"}})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.save"}})
	entities := driver.App.Service.Entities()
	if len(entities) != 4 || driver.App.activeForm != nil {
		t.Fatalf("consecutive clicks created %d entities, form=%p", len(entities), driver.App.activeForm)
	}
	foundSecond := false
	for _, entity := range entities {
		if entity.Title == "Second click" && entity.Kind == domain.KindSubtask {
			foundSecond = true
		}
	}
	if !foundSecond {
		t.Fatal("second consecutive click did not activate Save")
	}
}

func TestUXDriverCoordinateClick(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Coordinate created"}})
	var clickX, clickY int
	driver.App.Application.QueueUpdateDraw(func() {
		x, y, width, height := driver.App.activeForm.Form.GetButton(0).GetRect()
		clickX, clickY = x+width/2, y+height/2
	})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{X: clickX, Y: clickY}})
	if len(driver.App.Service.Entities()) != 3 || driver.App.activeForm != nil {
		t.Fatal("coordinate click on Save did not create the task")
	}
}

func TestUXDriverDescriptionResizeKeepsControlsUsable(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), uxScenarioTimeout())
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Tab"}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "Resizable description"}})
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.description"}})
	longDescription := strings.TrimSuffix(strings.Repeat("Markdown line\n", 20), "\n")
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: longDescription}})
	large, err := driver.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	largeHeight := controlByID(t, large.Controls, "entity-form.description").Bounds.Height
	if largeHeight <= 5 || controlByID(t, large.Controls, "entity-form.description").Value != longDescription {
		t.Fatalf("large Description = %#v", controlByID(t, large.Controls, "entity-form.description"))
	}
	performUXAction(t, driver, ctx, ux.Action{Resize: &ux.ResizeAction{Width: 80, Height: 24}})
	small, err := driver.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	smallDescription := controlByID(t, small.Controls, "entity-form.description")
	if smallDescription.Bounds.Height < 3 || smallDescription.Bounds.Height >= largeHeight || smallDescription.Value != longDescription {
		t.Fatalf("small Description = %#v, large height = %d", smallDescription, largeHeight)
	}
	for _, id := range []string{"entity-form.title", "entity-form.priority", "entity-form.save", "entity-form.cancel"} {
		control := controlByID(t, small.Controls, id)
		if !control.Visible || control.Bounds.Y+control.Bounds.Height > 24 {
			t.Fatalf("small control %s = %#v", id, control)
		}
	}
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.save"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Enter"}})
	editing, err := driver.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	editHeight := controlByID(t, editing.Controls, "entity-form.description").Bounds.Height
	performUXAction(t, driver, ctx, ux.Action{Resize: &ux.ResizeAction{Width: 120, Height: 40}})
	resized, err := driver.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	resizedDescription := controlByID(t, resized.Controls, "entity-form.description")
	if resizedDescription.Bounds.Height <= editHeight || resizedDescription.Value != longDescription {
		t.Fatalf("resized edit Description = %#v, previous height = %d", resizedDescription, editHeight)
	}
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.cancel"}})
	closed, err := driver.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if closed.Page != "main" {
		t.Fatalf("Cancel left page %q", closed.Page)
	}
	found := false
	for _, entity := range driver.App.Service.Entities() {
		if entity.Title == "Resizable description" {
			found = true
			if entity.Description != longDescription {
				t.Fatalf("saved Description = %q, want %q", entity.Description, longDescription)
			}
		}
	}
	if !found {
		t.Fatal("resizable Description entity was not saved")
	}
}

func TestUXDriverRejectsInvalidInput(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := driver.Perform(ctx, ux.Action{Key: &ux.KeyAction{Key: "NotAKey"}}); err == nil {
		t.Fatal("unknown key accepted")
	}
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{ControlID: "missing"}}); err == nil {
		t.Fatal("unknown control accepted")
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{ControlID: "main.entities"}}); err == nil {
		t.Fatal("covered main control accepted")
	}
	var disableErr error
	if err := driver.syncWith(ctx, func() {
		disableErr = driver.App.SetUXControlEnabled("entity-form.title", false)
	}); err != nil {
		t.Fatal(err)
	}
	if disableErr != nil {
		t.Fatal(disableErr)
	}
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{ControlID: "entity-form.title"}}); err == nil {
		t.Fatal("disabled control accepted")
	}
	if err := driver.Perform(ctx, ux.Action{Click: &ux.ClickAction{X: -1, Y: 0}}); err == nil {
		t.Fatal("negative click accepted")
	}
	if err := driver.Perform(ctx, ux.Action{}); err == nil {
		t.Fatal("empty action accepted")
	}
}

func TestUXDriverRepeatedStartClose(t *testing.T) {
	for range 50 {
		driver, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if err := driver.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestUXDriverSingleSessionCloseAndRestart(t *testing.T) {
	originalStyles := tview.Styles
	driver, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{})
	if err != nil {
		t.Fatal(err)
	}
	root := driver.App.Service.Root()
	if _, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{}); !errors.Is(err, ErrUXSessionActive) {
		t.Fatalf("second Start() error = %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := driver.Close(ctx); err != nil {
		t.Fatalf("Close(): %v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("temporary project remains: %v", err)
	}
	if tview.Styles != originalStyles {
		t.Fatal("tview.Styles was not restored")
	}
	select {
	case <-driver.watcherDone:
	case <-ctx.Done():
		t.Fatal("lifetime watcher did not stop")
	}

	restarted, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{})
	if err != nil {
		t.Fatalf("Start() after Close: %v", err)
	}
	if err := restarted.Close(ctx); err != nil {
		t.Fatalf("Close(restarted): %v", err)
	}
}

func TestUXDriverContextCancellationCleansResources(t *testing.T) {
	lifetime, cancelLifetime := context.WithCancel(context.Background())
	driver, err := StartUXDriver(lifetime, testUXFixture(), UXDriverOptions{})
	if err != nil {
		t.Fatal(err)
	}
	root := driver.App.Service.Root()
	cancelLifetime()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := driver.Close(ctx); err != nil {
		t.Fatalf("Close() after cancellation: %v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("temporary project remains: %v", err)
	}
	if err := driver.Perform(ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}}); err == nil {
		t.Fatal("Perform after cancellation succeeded")
	}
	select {
	case <-driver.watcherDone:
	case <-ctx.Done():
		t.Fatal("cancellation watcher did not stop")
	}
}

func TestUXDriverApplicationErrorIsReportedAndCleaned(t *testing.T) {
	driver, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{})
	if err != nil {
		t.Fatal(err)
	}
	root := driver.App.Service.Root()
	driver.Screen.PostEvent(tcell.NewEventError(errors.New("injected failure")))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	select {
	case err, ok := <-driver.Errors():
		if !ok || err == nil || !strings.Contains(err.Error(), "injected failure") {
			t.Fatalf("Errors() = %v, open=%t", err, ok)
		}
	case <-ctx.Done():
		t.Fatal("application error was not reported")
	}
	if err := driver.Close(ctx); err == nil || !strings.Contains(err.Error(), "injected failure") {
		t.Fatalf("Close() error = %v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("temporary project remains: %v", err)
	}
	restarted, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{})
	if err != nil {
		t.Fatalf("Start() after application error: %v", err)
	}
	if err := restarted.Close(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestUXDriverUnexpectedStopAndCanceledCloseStillCleanUp(t *testing.T) {
	driver, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{})
	if err != nil {
		t.Fatal(err)
	}
	root := driver.App.Service.Root()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Stopping the app from inside the event loop makes syncWith report the
	// stopped application; the stop itself is what the test asserts below.
	_ = driver.syncWith(ctx, func() { driver.App.Application.Stop() })
	waitContext, cancelWaitForRun := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelWaitForRun()
	select {
	case <-driver.runDone:
	case <-waitContext.Done():
		t.Fatal("application did not stop after unexpected stop")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := driver.Close(canceled); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("Close(canceled) error = %v", err)
	}
	ctx, cancelWait := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelWait()
	if err := driver.Close(ctx); err != nil {
		t.Fatalf("eventual Close() error = %v", err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("temporary project remains: %v", err)
	}
}

func TestUXDriverQuitInputsDoNotStopApplication(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "q"}})
	if snapshot := takeUXSnapshot(t, driver, ctx); snapshot.Page != "main" {
		t.Fatalf("main-page q changed page to %q", snapshot.Page)
	}
	select {
	case <-driver.runDone:
		t.Fatal("main-page q stopped the UX application")
	default:
	}
	if err := driver.syncWith(ctx, func() { driver.App.ShowTrash() }); err != nil {
		t.Fatal(err)
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "q"}})
	if snapshot := takeUXSnapshot(t, driver, ctx); snapshot.Page != "trash" {
		t.Fatalf("non-main-page q changed page to %q", snapshot.Page)
	}
	if err := driver.injectKeyEvent(ctx, tcell.KeyCtrlC, 0, tcell.ModCtrl); err != nil {
		t.Fatal(err)
	}
	if snapshot := takeUXSnapshot(t, driver, ctx); snapshot.Page != "trash" {
		t.Fatalf("Ctrl+C changed page to %q", snapshot.Page)
	}
	select {
	case <-driver.runDone:
		t.Fatal("quit inputs stopped the UX application")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestUXDriverCanceledSyncCannotCompleteNextAction(t *testing.T) {
	driver := startTestUXDriver(t)
	entered := make(chan struct{})
	release := make(chan struct{})
	updateDone := make(chan struct{})
	go func() {
		driver.App.Application.QueueUpdateDraw(func() {
			close(entered)
			<-release
		})
		close(updateDone)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("UI loop did not enter blocking update")
	}
	canceled, cancelAction := context.WithCancel(context.Background())
	cancelAction()
	if err := driver.Perform(canceled, ux.Action{Key: &ux.KeyAction{Key: "Down"}}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Perform() error = %v", err)
	}
	secondDone := make(chan error, 1)
	go func() {
		secondDone <- driver.Perform(context.Background(), ux.Action{Key: &ux.KeyAction{Key: "Insert"}})
	}()
	close(release)
	select {
	case err := <-secondDone:
		if err != nil {
			t.Fatalf("second Perform(): %v", err)
		}
	case <-ctx.Done():
		t.Fatal("second action did not complete")
	}
	if driver.App.activeForm == nil {
		t.Fatal("second action returned before Insert was processed")
	}
	select {
	case <-updateDone:
	case <-ctx.Done():
		t.Fatal("blocking update did not finish")
	}
}

func TestUXDriverStartWithCanceledContextReleasesSession(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := StartUXDriver(ctx, ux.Fixture{Version: ux.CurrentFixtureVersion, Entities: []ux.FixtureEntity{}}, UXDriverOptions{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Start(canceled) error = %v", err)
	}
	driver, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{})
	if err != nil {
		t.Fatalf("Start() after canceled startup: %v", err)
	}
	closeContext, cancelClose := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelClose()
	if err := driver.Close(closeContext); err != nil {
		t.Fatal(err)
	}
}

func startTestUXDriver(t *testing.T) *UXDriver {
	t.Helper()

	driver, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{Width: 120, Height: 40})
	if err != nil {
		t.Fatalf("StartUXDriver(): %v", err)
	}
	if width, height := driver.Screen.Size(); width != 120 || height != 40 {
		t.Fatalf("initial screen size = %dx%d", width, height)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := driver.Close(ctx); err != nil {
			t.Errorf("Close(): %v", err)
		}
	})
	return driver
}

func testUXFixture() ux.Fixture {
	return ux.Fixture{
		Version: ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{
			{ID: "epic", Kind: "epic", Title: "Epic", State: "open", Priority: 10},
			{ID: "story", Kind: "story", Title: "Story", ParentID: "epic", State: "ready", Priority: 20},
		},
	}
}

func uxScenarioTimeout() time.Duration {
	if uxRaceBuild {
		return 120 * time.Second
	}
	return 30 * time.Second
}

func performUXAction(t *testing.T, driver *UXDriver, ctx context.Context, action ux.Action) {
	t.Helper()

	if err := driver.Perform(ctx, action); err != nil {
		t.Fatalf("Perform(%#v): %v", action, err)
	}
}

func TestUXDriverStorageWriteAndRecovery(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	action := ux.Action{StorageWrite: &ux.StorageWriteAction{
		Path: ".tasking/entities/EPI-01ARZ3NDEKTSV4RRFFQ69G5FAV.md", Content: "not markdown",
	}}
	performUXAction(t, driver, ctx, action)
	if issues, err := driver.App.Service.Validate(); err != nil || len(issues) == 0 {
		t.Fatalf("malformed storage issues = %#v, %v", issues, err)
	}
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "v"}})
	if snapshot := takeUXSnapshot(t, driver, ctx); snapshot.Page != "diagnostics" || !strings.Contains(snapshot.Text, "parse") {
		t.Fatalf("diagnostics snapshot = %#v", snapshot)
	}
	action.StorageWrite.Content = `---
schema: 1
id: EPI-01ARZ3NDEKTSV4RRFFQ69G5FAV
kind: epic
title: Repaired external entity
priority: 0
created_at: 2026-01-01T00:00:00Z
updated_at: 2026-01-01T00:00:00Z
completed_at: null
reopened_at: null
deleted_at: null
---

Repaired.
`
	performUXAction(t, driver, ctx, action)
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "r"}})
	if issues, err := driver.App.Service.Validate(); err != nil || len(issues) != 0 {
		t.Fatalf("repaired storage issues = %#v, %v", issues, err)
	}
	if snapshot := takeUXSnapshot(t, driver, ctx); !strings.Contains(snapshot.Text, "Storage is valid") {
		t.Fatalf("recovered diagnostics = %q", snapshot.Text)
	}
	if content, err := os.ReadFile(driver.App.Service.Root() + string(os.PathSeparator) + storage.ProjectDirName + string(os.PathSeparator) + "entities" + string(os.PathSeparator) + "EPI-01ARZ3NDEKTSV4RRFFQ69G5FAV.md"); err != nil || !strings.Contains(string(content), "Repaired external entity") {
		t.Fatalf("repaired content = %q, %v", content, err)
	}
	entityID := driver.App.Service.Tree("")[0].Entity.ID
	documentAction := ux.Action{StorageWrite: &ux.StorageWriteAction{
		Path:    ".tasking/documents/DOC-01ARZ3NDEKTSV4RRFFQ69G5FAV.md",
		Content: "---\nschema: 1\nid: DOC-01ARZ3NDEKTSV4RRFFQ69G5FAV\ntitle: External document\nentity_id: " + string(entityID) + "\ncreated_at: 2026-01-01T00:00:00Z\nupdated_at: 2026-01-01T00:00:00Z\ndeleted_at: null\n---\n\n# External document\n",
	}}
	performUXAction(t, driver, ctx, documentAction)
	if documents := driver.App.Service.ListDocuments(entityID); len(documents) != 1 || documents[0].Title != "External document" {
		t.Fatalf("external documents = %#v", documents)
	}
	if err := driver.syncWith(ctx, func() { driver.App.ShowDocuments(entityID) }); err != nil {
		t.Fatal(err)
	}
	if snapshot := takeUXSnapshot(t, driver, ctx); snapshot.Page != "documents" || !strings.Contains(snapshot.Text, "External document") {
		t.Fatalf("external document snapshot = %#v", snapshot)
	}
}

func TestUXDriverRestartRestoresSessionAndFallsBack(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "Down"}})
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "]"}})
	selected := driver.App.selected
	proportion := driver.App.Session.TreeProportion
	if selected == "" || proportion <= 0 {
		t.Fatalf("session before restart = %#v", driver.App.Session)
	}
	performUXAction(t, driver, ctx, ux.Action{Restart: &ux.RestartAction{}})
	if driver.App.selected != selected || driver.App.Session.TreeProportion != proportion {
		t.Fatalf("restored selection = %s, proportion = %d", driver.App.selected, driver.App.Session.TreeProportion)
	}
	if _, err := os.Stat(state.Path(driver.App.Service.Root())); err != nil {
		t.Fatalf("saved session state: %v", err)
	}
	if err := driver.syncWith(ctx, func() {
		if err := driver.App.Service.Delete(context.Background(), selected); err != nil {
			t.Error(err)
		}
		driver.App.Refresh()
		driver.App.selected = selected
	}); err != nil {
		t.Fatal(err)
	}
	performUXAction(t, driver, ctx, ux.Action{Restart: &ux.RestartAction{}})
	if driver.App.selected == "" || driver.App.selected == selected {
		t.Fatalf("fallback selection = %q, deleted = %q", driver.App.selected, selected)
	}
}
