package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

func storageRebindFixture() ux.Fixture {
	return ux.Fixture{
		Version: ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{
			{ID: "epic", Kind: "epic", Title: "Rebind epic"},
			{ID: "story", Kind: "story", Title: "Rebind story", ParentID: "epic"},
			{ID: "parent", Kind: "task", Title: "Parent task", ParentID: "story"},
			{ID: "blocker", Kind: "subtask", Title: "Blocking subtask", ParentID: "parent", DependsOn: []string{"other"}},
			{ID: "other", Kind: "subtask", Title: "Other subtask", ParentID: "parent"},
			{ID: "dependent", Kind: "task", Title: "Dependent task", ParentID: "story", DependsOn: []string{"blocker"}},
		},
		Documents: []ux.FixtureDocument{{ID: "spec", Title: "Spec doc", EntityID: "blocker", Content: "# Spec\n"}},
	}
}

func startRebindDriver(t *testing.T, ctx context.Context, fixture ux.Fixture) *UXDriver {
	t.Helper()
	driver, err := StartUXDriver(ctx, fixture, UXDriverOptions{Width: 120, Height: 40, Locale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = driver.Close(context.Background()) })
	return driver
}

func countMarkdownFiles(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			count++
		}
	}
	return count
}

func TestUXStorageWriteRebindsStaleEntityIDsAcrossSessions(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	fixture := storageRebindFixture()

	d1 := startRebindDriver(t, ctx, fixture)
	subID1, ok := d1.App.UXEntityID("blocker")
	if !ok {
		t.Fatal("blocker fixture ID missing in session 1")
	}
	otherID1, _ := d1.App.UXEntityID("other")
	if _, err := d1.App.Service.LinkRelated(ctx, subID1, otherID1); err != nil {
		t.Fatal(err)
	}
	if err := d1.App.Service.Reload(); err != nil {
		t.Fatal(err)
	}
	ent1, err := d1.App.Service.Get(subID1)
	if err != nil {
		t.Fatal(err)
	}
	updated1 := *ent1
	completed := time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC)
	updated1.CompletedAt = &completed
	updated1.Result = "Completed by external storage_write"
	data1, err := storage.MarshalEntity(&updated1)
	if err != nil {
		t.Fatal(err)
	}
	path1 := ".tasking/entities/" + string(subID1) + ".md"
	if err := d1.Perform(ctx, ux.Action{StorageWrite: &ux.StorageWriteAction{Path: path1, Content: string(data1)}}); err != nil {
		t.Fatalf("session 1 local storage_write: %v", err)
	}
	if got, err := d1.App.Service.Get(subID1); err != nil || got.CompletedAt == nil {
		t.Fatalf("session 1 local storage_write did not complete entity: %+v %v", got, err)
	}
	if err := d1.Close(ctx); err != nil {
		t.Fatal(err)
	}

	d2 := startRebindDriver(t, ctx, fixture)
	subID2, _ := d2.App.UXEntityID("blocker")
	otherID2, _ := d2.App.UXEntityID("other")
	parentID2, _ := d2.App.UXEntityID("parent")
	if subID2 == subID1 {
		t.Fatal("sessions must have distinct ULIDs")
	}
	if _, err := d2.App.Service.LinkRelated(ctx, subID2, otherID2); err != nil {
		t.Fatal(err)
	}
	if err := d2.App.Service.Reload(); err != nil {
		t.Fatal(err)
	}
	beforeEntities := len(d2.App.Service.Entities())
	entityDir := filepath.Join(d2.App.Service.Root(), storage.ProjectDirName, storage.EntitiesDirName)
	beforeFiles := countMarkdownFiles(t, entityDir)

	if err := d2.Perform(ctx, ux.Action{StorageWrite: &ux.StorageWriteAction{Path: path1, Content: string(data1)}}); err != nil {
		t.Fatalf("session 2 replayed storage_write: %v", err)
	}

	if _, err := os.Stat(storage.EntityPath(d2.App.Service.Root(), subID1)); !os.IsNotExist(err) {
		t.Fatalf("stale session 1 file must not be created in session 2: stat err = %v", err)
	}
	got, err := d2.App.Service.Get(subID2)
	if err != nil {
		t.Fatal(err)
	}
	if got.CompletedAt == nil || got.Result != "Completed by external storage_write" {
		t.Fatalf("current fixture entity was not updated: completed=%v result=%q", got.CompletedAt, got.Result)
	}
	if got.ParentID != parentID2 {
		t.Fatalf("parent = %s, want current session parent %s", got.ParentID, parentID2)
	}
	if len(got.DependsOn) != 1 || got.DependsOn[0] != otherID2 || slices.Contains(got.DependsOn, otherID1) {
		t.Fatalf("depends_on = %v, want [%s] without stale %s", got.DependsOn, otherID2, otherID1)
	}
	if !slices.Contains(got.RelatedTo, otherID2) || slices.Contains(got.RelatedTo, otherID1) {
		t.Fatalf("related_to = %v, want current %s and no stale %s", got.RelatedTo, otherID2, otherID1)
	}
	onDisk, err := storage.ReadEntityFile(storage.EntityPath(d2.App.Service.Root(), subID2))
	if err != nil || onDisk.ID != subID2 || onDisk.ParentID != parentID2 {
		t.Fatalf("canonical file content = %+v, err = %v", onDisk, err)
	}
	if afterEntities := len(d2.App.Service.Entities()); afterEntities != beforeEntities {
		t.Fatalf("entity count changed %d -> %d (orphan entity)", beforeEntities, afterEntities)
	}
	if afterFiles := countMarkdownFiles(t, entityDir); afterFiles != beforeFiles {
		t.Fatalf("entity file count changed %d -> %d (orphan file)", beforeFiles, afterFiles)
	}
}

func TestUXStorageWriteRebindsDocumentAcrossSessions(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	fixture := storageRebindFixture()

	d1 := startRebindDriver(t, ctx, fixture)
	taskID1, _ := d1.App.UXEntityID("blocker")
	docs1 := d1.App.Service.ListDocuments(taskID1)
	if len(docs1) != 1 {
		t.Fatalf("session 1 docs = %d, want 1", len(docs1))
	}
	doc1 := *docs1[0]
	doc1.Content = "# Updated external content\n"
	data1, err := storage.MarshalDocument(&doc1)
	if err != nil {
		t.Fatal(err)
	}
	path1 := ".tasking/documents/" + string(doc1.ID) + ".md"
	if err := d1.Perform(ctx, ux.Action{StorageWrite: &ux.StorageWriteAction{Path: path1, Content: string(data1)}}); err != nil {
		t.Fatalf("session 1 doc storage_write: %v", err)
	}
	if err := d1.Close(ctx); err != nil {
		t.Fatal(err)
	}

	d2 := startRebindDriver(t, ctx, fixture)
	taskID2, _ := d2.App.UXEntityID("blocker")
	docs2 := d2.App.Service.ListDocuments(taskID2)
	if len(docs2) != 1 || docs2[0].ID == doc1.ID {
		t.Fatalf("session 2 docs = %+v", docs2)
	}
	docID2 := docs2[0].ID
	docDir := filepath.Join(d2.App.Service.Root(), storage.ProjectDirName, storage.DocumentsDirName)
	beforeFiles := countMarkdownFiles(t, docDir)

	if err := d2.Perform(ctx, ux.Action{StorageWrite: &ux.StorageWriteAction{Path: path1, Content: string(data1)}}); err != nil {
		t.Fatalf("session 2 doc storage_write: %v", err)
	}
	if _, err := os.Stat(storage.DocumentPath(d2.App.Service.Root(), doc1.ID)); !os.IsNotExist(err) {
		t.Fatalf("stale document file must not exist: %v", err)
	}
	got, err := d2.App.Service.GetDocument(docID2)
	if err != nil || got.Content != "# Updated external content" || got.EntityID != taskID2 {
		t.Fatalf("rebound document = %+v, err = %v", got, err)
	}
	if afterFiles := countMarkdownFiles(t, docDir); afterFiles != beforeFiles {
		t.Fatalf("document file count changed %d -> %d", beforeFiles, afterFiles)
	}
}

func TestUXStorageWriteLocalVerbatimAndCorruptPassthrough(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	driver := startRebindDriver(t, ctx, storageRebindFixture())
	taskID, _ := driver.App.UXEntityID("blocker")
	ent, err := driver.App.Service.Get(taskID)
	if err != nil {
		t.Fatal(err)
	}
	copyEnt := *ent
	copyEnt.Priority = 77
	marshaled, err := storage.MarshalEntity(&copyEnt)
	if err != nil {
		t.Fatal(err)
	}
	content := strings.Replace(string(marshaled), "---\n", "---\n# keep this local comment verbatim\n", 1)
	relPath := ".tasking/entities/" + string(taskID) + ".md"
	if err := driver.Perform(ctx, ux.Action{StorageWrite: &ux.StorageWriteAction{Path: relPath, Content: content}}); err != nil {
		t.Fatalf("local storage_write: %v", err)
	}
	onDisk, err := os.ReadFile(filepath.Join(driver.App.Service.Root(), filepath.FromSlash(relPath)))
	if err != nil || string(onDisk) != content {
		t.Fatalf("local file was not written verbatim: err=%v", err)
	}

	corrupt := "---\nschema: 1\nid: [unclosed\n"
	corruptPath := ".tasking/entities/BAD-corrupt.md"
	_ = driver.Perform(ctx, ux.Action{StorageWrite: &ux.StorageWriteAction{Path: corruptPath, Content: corrupt}})
	corruptDisk, err := os.ReadFile(filepath.Join(driver.App.Service.Root(), filepath.FromSlash(corruptPath)))
	if err != nil || string(corruptDisk) != corrupt {
		t.Fatalf("corrupt storage_write not written at original path: %q err=%v", corruptDisk, err)
	}
}

func TestUXReplayReportRebindsStorageWriteEndToEnd(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	projectRoot := t.TempDir()
	if _, err := storage.Initialize(projectRoot); err != nil {
		t.Fatal(err)
	}
	writeUXRebindDefinition(t, filepath.Join(projectRoot, ".tasking", "ux", "personas", "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
	writeUXRebindDefinition(t, filepath.Join(projectRoot, ".tasking", "ux", "scenarios", "external-complete.yaml"), `id: external-complete
version: 1
title: External completion via storage write
goal: Complete a blocking subtask externally so the dependent task becomes ready
max_steps: 20
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Rebind epic
    - id: story
      kind: story
      title: Rebind story
      parent_id: epic
    - id: parent
      kind: task
      title: Parent task
      parent_id: story
    - id: blocker
      kind: subtask
      title: Blocking subtask
      parent_id: parent
      state: ready
      priority: 20
    - id: dependent
      kind: task
      title: Dependent task
      parent_id: story
      state: blocked
      priority: 20
      depends_on: [blocker]
success_criteria:
  - id: tree_visible
    description: Main tree remains visible
    control_id: main.entities
  - id: entities_preserved
    description: Fixture entity count is preserved
    state_min_entities: 5
`)

	var recordedDriver *UXDriver
	factory := func(ctx context.Context, scenario ux.Scenario, _ ux.Persona, options ux.SessionOptions) (ux.SessionDriver, error) {
		driver, err := StartUXDriver(ctx, scenario.Fixture, UXDriverOptions{Width: options.Width, Height: options.Height, Locale: options.Locale})
		if errors.Is(err, ErrUXSessionActive) {
			return nil, ux.ErrSessionActive
		}
		if err == nil && recordedDriver == nil {
			recordedDriver = driver
		}
		return driver, err
	}
	manager := ux.NewSessionManager(factory)
	defer func() { _ = manager.Shutdown(context.Background()) }()

	scenario, err := ux.LoadScenario(projectRoot, "external-complete")
	if err != nil {
		t.Fatal(err)
	}
	persona, err := ux.LoadPersona(projectRoot, "newcomer")
	if err != nil {
		t.Fatal(err)
	}
	session, err := manager.Start(ctx, scenario, persona, ux.SessionOptions{Locale: "en-US", Width: 120, Height: 40})
	if err != nil {
		t.Fatal(err)
	}
	if recordedDriver == nil {
		t.Fatal("recorded driver was not captured")
	}
	var entityID domain.ID
	for id, e := range recordedDriver.App.Service.Entities() {
		if e != nil && e.Title == "Blocking subtask" {
			entityID = id
		}
	}
	if entityID == "" {
		t.Fatal("Blocking subtask not found in recorded session")
	}
	entity, err := recordedDriver.App.Service.Get(entityID)
	if err != nil {
		t.Fatal(err)
	}
	updated := *entity
	completed := time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC)
	updated.CompletedAt = &completed
	updated.Result = "Externally unblocked"
	updated.UpdatedAt = completed
	content, err := storage.MarshalEntity(&updated)
	if err != nil {
		t.Fatal(err)
	}
	swAction := ux.Action{StorageWrite: &ux.StorageWriteAction{
		Path:    ".tasking/entities/" + string(entityID) + ".md",
		Content: string(content),
	}}
	if _, err := manager.Action(ctx, session.ID, "External write completes Blocking subtask", swAction); err != nil {
		t.Fatalf("record action: %v", err)
	}
	finished, err := manager.Finish(ctx, session.ID)
	if err != nil {
		t.Fatal(err)
	}
	source := ux.BuildReport(finished, "Record external storage_write")
	if !source.GoalAchieved {
		t.Fatalf("source report goal not achieved: %+v", source.Criteria)
	}
	if _, err := ux.NewStore(projectRoot).Save(source); err != nil {
		t.Fatal(err)
	}

	replayManager := ux.NewSessionManager(factory)
	defer func() { _ = replayManager.Shutdown(context.Background()) }()
	outcome, err := ux.ReplayReport(ctx, replayManager, projectRoot, source.ID)
	if err != nil {
		t.Fatalf("ReplayReport: %v", err)
	}
	if !outcome.Current.GoalAchieved || outcome.Current.ReplayOfReportID != source.ID {
		t.Fatalf("replay goal = %v, criteria = %+v", outcome.Current.GoalAchieved, outcome.Criteria)
	}
	for _, cr := range outcome.Criteria {
		if !cr.Same || !cr.CurrentAchieved {
			t.Fatalf("criterion mismatch: %+v", cr)
		}
	}
	if len(outcome.Baseline.Steps) != 1 || len(outcome.Current.Steps) != 1 {
		t.Fatalf("step counts = %d / %d", len(outcome.Baseline.Steps), len(outcome.Current.Steps))
	}
	baseAfter, curAfter := outcome.Baseline.Steps[0].After, outcome.Current.Steps[0].After
	if baseAfter == nil || curAfter == nil {
		t.Fatal("step after snapshots missing")
	}
	if baseAfter.State.EntityCount != curAfter.State.EntityCount {
		t.Fatalf("entity count baseline=%d replay=%d (orphan created)", baseAfter.State.EntityCount, curAfter.State.EntityCount)
	}
	for _, title := range []string{"Blocking subtask", "Dependent task"} {
		baseLine := lineContaining(baseAfter.Text, title)
		curLine := lineContaining(curAfter.Text, title)
		if baseLine == "" || baseLine != curLine {
			t.Fatalf("row %q mismatch:\nbaseline: %q\nreplay:   %q", title, baseLine, curLine)
		}
	}
}

func writeUXRebindDefinition(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func lineContaining(text, needle string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, needle) {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

func TestUXStorageWriteAmbiguousAndExtraStaleIDs(t *testing.T) {
	ctx := context.Background()
	fixture := storageRebindFixture()
	fixture.Entities = append(fixture.Entities, ux.FixtureEntity{
		ID: "twin", Kind: "subtask", Title: "Blocking subtask", ParentID: "parent",
	})
	app, err := NewUXApp(ctx, fixture, UXAppOptions{TempParent: t.TempDir(), Locale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	d := &UXDriver{App: app}

	otherID, _ := app.UXEntityID("other")
	parentID, _ := app.UXEntityID("parent")
	foreign, err := domain.NewEntity(domain.KindSubtask, "Blocking subtask", parentID, time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	foreignContent, err := storage.MarshalEntity(foreign)
	if err != nil {
		t.Fatal(err)
	}
	ambiguous := ux.StorageWriteAction{Path: ".tasking/entities/" + string(foreign.ID) + ".md", Content: string(foreignContent)}
	if got := d.rebindStorageWrite(ambiguous); got != ambiguous {
		t.Fatal("ambiguous entity title must fall back to original action")
	}

	extraStale, err := domain.NewID(domain.KindSubtask, time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	remapped, ok := remapStorageIDList(
		[]domain.ID{foreign.ID, otherID, extraStale},
		[]domain.ID{otherID},
		app.Service.Entities(),
		"",
	)
	if !ok || len(remapped) != 1 || remapped[0] != otherID {
		t.Fatalf("extra stale IDs must be dropped and current IDs kept: got %v, ok=%v", remapped, ok)
	}
}
