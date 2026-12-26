package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/theme"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestUXAppMaterializesFixtureInIsolation(t *testing.T) {
	root := t.TempDir()
	sourceRoot := filepath.Join(root, "source")
	if err := os.MkdirAll(sourceRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.Initialize(sourceRoot); err != nil {
		t.Fatal(err)
	}
	sourceService, err := service.Open(sourceRoot)
	if err != nil {
		t.Fatal(err)
	}
	sourceEpic, err := sourceService.Create(context.Background(), service.CreateInput{Kind: domain.KindEpic, Title: "Source epic"})
	if err != nil {
		t.Fatal(err)
	}
	sourceEntityPath := storage.EntityPath(sourceRoot, sourceEpic.ID)
	sourceEntity, err := os.ReadFile(sourceEntityPath)
	if err != nil {
		t.Fatal(err)
	}
	sourceConfig, err := os.ReadFile(filepath.Join(sourceRoot, storage.ProjectDirName, storage.ConfigFileName))
	if err != nil {
		t.Fatal(err)
	}

	stateHome := filepath.Join(root, "state")
	configHome := filepath.Join(root, "config")
	t.Setenv("XDG_STATE_HOME", stateHome)
	t.Setenv("XDG_CONFIG_HOME", configHome)
	if err := os.MkdirAll(filepath.Join(configHome, "tasking"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configHome, "tasking", storage.ConfigFileName), []byte("[invalid user config"), 0o644); err != nil {
		t.Fatal(err)
	}
	baseConfig := config.Default()
	baseConfig.Values["theme"] = "dark"
	themes := theme.Builtins()
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("fixture", 3*60*60))
	updatedAt := createdAt.Add(2 * time.Hour)
	completedAt := createdAt.Add(4 * time.Hour)
	fixture := ux.Fixture{
		Version: ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{
			{ID: "task", Kind: "task", Title: "Task", Description: "Fixture description", ParentID: "story", Priority: 30, State: "ready", DependsOn: []string{"other"}, CreatedAt: &createdAt, UpdatedAt: &updatedAt},
			{ID: "deleted-bug", Kind: "bug", Title: "Deleted bug", ParentID: "task", Priority: 40, State: "deleted"},
			{ID: "other", Kind: "task", Title: "Other", ParentID: "story", Priority: 20, State: "done", CompletedAt: &completedAt},
			{ID: "story", Kind: "story", Title: "Story", ParentID: "epic", Priority: 10, State: "open"},
			{ID: "epic", Kind: "epic", Title: "Epic", Priority: 5, State: "open"},
		},
		Documents: []ux.FixtureDocument{
			{ID: "research", Title: "Research 🚀", EntityID: "task", Content: "# Findings\n\nUnicode 世界"},
			{ID: "specification", Title: "Specification", EntityID: "task", Content: "Second document"},
			{ID: "epic-notes", Title: "Epic notes", EntityID: "epic", Content: "# Epic"},
		},
	}
	tempParent := filepath.Join(root, "temporary")
	if err := os.MkdirAll(tempParent, 0o755); err != nil {
		t.Fatal(err)
	}
	app, err := NewUXApp(context.Background(), fixture, UXAppOptions{
		Config: baseConfig, Themes: themes,
		Session: state.Session{TreeProportion: 3, DetailProportion: 4}, TempParent: tempParent,
	})
	if err != nil {
		t.Fatalf("NewUXApp(): %v", err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	temporaryRoot := app.Service.Root()
	if temporaryRoot == sourceRoot || filepath.Dir(temporaryRoot) != tempParent {
		t.Fatalf("UX root = %q, source = %q", temporaryRoot, sourceRoot)
	}
	if app.Config != baseConfig || app.Themes != themes || app.Session.TreeProportion != 3 || app.Session.DetailProportion != 4 {
		t.Fatalf("explicit dependencies were not applied: config=%p themes=%p session=%#v", app.Config, app.Themes, app.Session)
	}
	if !app.watcherDisabled {
		t.Fatal("UX watcher is enabled")
	}

	ids := map[string]domain.ID{}
	for _, fixtureID := range []string{"epic", "story", "task", "other", "deleted-bug"} {
		id, ok := app.UXEntityID(fixtureID)
		if !ok {
			t.Fatalf("fixture ID %q was not materialized", fixtureID)
		}
		ids[fixtureID] = id
	}
	entities := app.Service.Entities()
	if entities[ids["story"]].ParentID != ids["epic"] || entities[ids["task"]].ParentID != ids["story"] {
		t.Fatalf("fixture hierarchy = %#v", entities)
	}
	if strings.TrimSpace(entities[ids["task"]].Description) != "Fixture description" || entities[ids["task"]].Priority != 30 {
		t.Fatalf("fixture task = %#v", entities[ids["task"]])
	}
	if len(entities[ids["task"]].DependsOn) != 1 || entities[ids["task"]].DependsOn[0] != ids["other"] {
		t.Fatalf("fixture dependencies = %#v", entities[ids["task"]].DependsOn)
	}
	if !entities[ids["task"]].CreatedAt.Equal(createdAt) || !entities[ids["task"]].UpdatedAt.Equal(updatedAt) {
		t.Fatalf("fixture task timestamps = %#v", entities[ids["task"]])
	}
	if entities[ids["task"]].CompletedAt != nil {
		t.Fatal("active fixture task received completed_at")
	}
	if other := entities[ids["other"]]; other.CompletedAt == nil || !other.CompletedAt.Equal(completedAt) {
		t.Fatalf("fixture completion timestamp = %#v", other.CompletedAt)
	}
	for fixtureID, expected := range map[string]domain.State{
		"epic": domain.StateOpen, "story": domain.StateOpen, "task": domain.StateReady,
		"other": domain.StateDone, "deleted-bug": domain.StateDeleted,
	} {
		if actual := domain.EntityState(entities, ids[fixtureID]); actual != expected {
			t.Errorf("state %s = %s, want %s", fixtureID, actual, expected)
		}
	}

	documents := app.Service.ListDocuments(ids["task"])
	if len(documents) != 2 {
		t.Fatalf("fixture task documents = %#v", documents)
	}
	titles := map[domain.DocumentID]string{}
	for _, document := range documents {
		titles[document.ID] = document.Title
		if document.EntityID != ids["task"] {
			t.Fatalf("document entity = %s, want %s", document.EntityID, ids["task"])
		}
	}
	foundResearch := false
	for id, title := range titles {
		if title != "Research 🚀" {
			continue
		}
		foundResearch = true
		document, err := app.Service.GetDocument(id)
		if err != nil || document.Content != "# Findings\n\nUnicode 世界" {
			t.Fatalf("fixture research document = %#v, %v", document, err)
		}
	}
	if !foundResearch || len(app.Service.ListDocuments(ids["epic"])) != 1 {
		t.Fatalf("fixture document links = %#v", titles)
	}

	app.Select(ids["task"])
	app.flushSession()
	for _, projectRoot := range []string{sourceRoot, temporaryRoot} {
		if _, err := os.Stat(state.Path(projectRoot)); !os.IsNotExist(err) {
			t.Errorf("session state written for %s: %v", projectRoot, err)
		}
	}
	if os.Getenv("XDG_STATE_HOME") != stateHome || os.Getenv("XDG_CONFIG_HOME") != configHome {
		t.Fatal("NewUXApp changed XDG environment")
	}
	settings := app.ShowSettings()
	settings.Scope.SetCurrentOption(0)
	selectSettingsTheme(t, settings, "light")
	if err := settings.Save(); err == nil {
		t.Fatal("UX user settings write was allowed")
	}
	settings.Scope.SetCurrentOption(1)
	if err := settings.Save(); err != nil {
		t.Fatalf("save temporary project settings: %v", err)
	}
	if app.Config.String("theme") != "light" {
		t.Fatalf("saved project theme = %q", app.Config.String("theme"))
	}
	projectConfigPath := filepath.Join(temporaryRoot, storage.ProjectDirName, storage.ConfigFileName)
	savedProjectConfig, err := os.ReadFile(projectConfigPath)
	if err != nil || !strings.Contains(string(savedProjectConfig), "theme: light") {
		t.Fatalf("temporary project config = %q, %v", savedProjectConfig, err)
	}
	selectSettingsTheme(t, settings, "dark")
	if err := settings.ApplySession(); err != nil {
		t.Fatalf("ApplySession(): %v", err)
	}
	if app.Config.String("theme") != "dark" {
		t.Fatalf("session theme = %q", app.Config.String("theme"))
	}
	afterSessionConfig, err := os.ReadFile(projectConfigPath)
	if err != nil || string(afterSessionConfig) != string(savedProjectConfig) {
		t.Fatalf("ApplySession changed project config: %q, %v", afterSessionConfig, err)
	}
	settings.ResetKey.SetCurrentOption(0)
	if err := settings.Reset(); err != nil {
		t.Fatalf("Reset(): %v", err)
	}
	afterResetConfig, err := os.ReadFile(projectConfigPath)
	if err != nil || strings.Contains(string(afterResetConfig), "theme:") {
		t.Fatalf("Reset did not remove temporary project theme: %q, %v", afterResetConfig, err)
	}
	settings.Close()
	if baseConfig.String("theme") != "dark" {
		t.Fatal("base configuration was mutated")
	}

	actualSourceEntity, err := os.ReadFile(sourceEntityPath)
	if err != nil || string(actualSourceEntity) != string(sourceEntity) {
		t.Fatalf("source entity changed: %q, %v", actualSourceEntity, err)
	}
	actualSourceConfig, err := os.ReadFile(filepath.Join(sourceRoot, storage.ProjectDirName, storage.ConfigFileName))
	if err != nil || string(actualSourceConfig) != string(sourceConfig) {
		t.Fatalf("source config changed: %q, %v", actualSourceConfig, err)
	}
	if len(sourceService.Entities()) != 1 {
		t.Fatal("source service entities changed")
	}
	if err := app.CloseUX(); err != nil {
		t.Fatalf("CloseUX(): %v", err)
	}
	if _, err := os.Stat(temporaryRoot); !os.IsNotExist(err) {
		t.Fatalf("temporary UX root remains: %v", err)
	}
	if err := app.CloseUX(); err != nil {
		t.Fatalf("second CloseUX(): %v", err)
	}
}

func TestUXAppMaterializesDoneParentWithDeletedChild(t *testing.T) {
	fixture := ux.Fixture{
		Version: ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{
			{ID: "epic", Kind: "epic", Title: "Epic", State: "done"},
			{ID: "story", Kind: "story", Title: "Story", ParentID: "epic", State: "done"},
			{ID: "task", Kind: "task", Title: "Task", ParentID: "story", State: "done"},
			{ID: "bug", Kind: "bug", Title: "Bug", ParentID: "task", State: "deleted"},
		},
	}
	app, err := NewUXApp(context.Background(), fixture, UXAppOptions{TempParent: t.TempDir()})
	if err != nil {
		t.Fatalf("NewUXApp(): %v", err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	for _, fixtureID := range []string{"epic", "story", "task"} {
		id, _ := app.UXEntityID(fixtureID)
		if state := domain.EntityState(app.Service.Entities(), id); state != domain.StateDone {
			t.Errorf("%s state = %s, want done", fixtureID, state)
		}
	}
}

func TestUXAppAllowsDeclaredStatesInsideDeletedSubtree(t *testing.T) {
	fixture := ux.Fixture{
		Version: ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{
			{ID: "epic", Kind: "epic", Title: "Epic", State: "deleted"},
			{ID: "story", Kind: "story", Title: "Story", ParentID: "epic", State: "open"},
			{ID: "task", Kind: "task", Title: "Task", ParentID: "story", State: "ready"},
		},
	}
	app, err := NewUXApp(context.Background(), fixture, UXAppOptions{TempParent: t.TempDir()})
	if err != nil {
		t.Fatalf("NewUXApp(): %v", err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	for _, fixtureID := range []string{"epic", "story", "task"} {
		id, _ := app.UXEntityID(fixtureID)
		if state := domain.EntityState(app.Service.Entities(), id); state != domain.StateDeleted {
			t.Errorf("%s state = %s, want deleted", fixtureID, state)
		}
	}
}

func TestUXAppRejectsInvalidFixtureWithoutTemporaryArtifacts(t *testing.T) {
	root := t.TempDir()
	_, err := NewUXApp(context.Background(), ux.Fixture{}, UXAppOptions{TempParent: root})
	if err == nil || !strings.Contains(err.Error(), "validate UX fixture") {
		t.Fatalf("NewUXApp() error = %v", err)
	}
	entries, readErr := os.ReadDir(root)
	if readErr != nil || len(entries) != 0 {
		t.Fatalf("temporary artifacts = %#v, %v", entries, readErr)
	}
}

func TestUXAppLoadsCustomThemeFixture(t *testing.T) {
	fixture := ux.Fixture{
		Version:  ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{{ID: "epic", Kind: "epic", Title: "Theme fixture"}},
		Themes: []ux.FixtureTheme{{
			ID: "ocean", Content: "name: ocean\nlabel: Ocean\nprimitive-background: \"#010203\"\naccent: \"#040506\"\n",
		}},
	}
	app, err := NewUXApp(context.Background(), fixture, UXAppOptions{TempParent: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	custom, ok := app.Themes.Get("ocean")
	if !ok || custom.DisplayName() != "Ocean" || custom.Styles.PrimitiveBackgroundColor != tcell.GetColor("#010203") {
		t.Fatalf("custom fixture theme = %#v, %v", custom, ok)
	}
	if !strings.HasPrefix(custom.Source, app.Service.Root()) {
		t.Fatalf("custom theme source = %q, root = %q", custom.Source, app.Service.Root())
	}
	settings := app.ShowSettings()
	selected := false
	for index, available := range settings.themes {
		if available.DisplayName() == "Ocean" {
			settings.Theme.SetCurrentOption(index)
			selected = true
			break
		}
	}
	if !selected {
		t.Fatal("custom theme label is not selectable")
	}
	if err := settings.ApplySession(); err != nil {
		t.Fatal(err)
	}
	if app.ColorTheme.Name != "ocean" || app.Config.String("theme") != "ocean" {
		t.Fatalf("applied custom theme = %#v", app.ColorTheme)
	}
}

func TestUXAppLoadsConfigurationLayers(t *testing.T) {
	fixture := ux.Fixture{
		Version:  ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{{ID: "epic", Kind: "epic", Title: "Configuration fixture"}},
		Configuration: &ux.FixtureConfiguration{
			User:    "theme: dark\nsearch:\n  limit: 7\n",
			Project: "theme: light\nsearch:\n  group: kind\n",
		},
	}
	app, err := NewUXApp(context.Background(), fixture, UXAppOptions{TempParent: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	if app.Config.String("theme") != "light" || app.Config.Source("theme") != "project" {
		t.Fatalf("project theme = %q, source = %q", app.Config.String("theme"), app.Config.Source("theme"))
	}
	if value, err := app.Config.Int("search.limit"); err != nil || value != 7 || app.Config.Source("search.limit") != "user" {
		t.Fatalf("user search limit = %d, source = %q, error = %v", value, app.Config.Source("search.limit"), err)
	}
	if app.Config.String("search.group") != "kind" || app.Config.Source("search.group") != "project" {
		t.Fatalf("project search group = %q, source = %q", app.Config.String("search.group"), app.Config.Source("search.group"))
	}
	content, err := os.ReadFile(filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.ConfigFileName))
	if err != nil || !strings.Contains(string(content), "theme: light") {
		t.Fatalf("fixture project config = %q, %v", content, err)
	}
	settings := app.ShowSettings()
	sources := settings.Sources.GetText(true)
	if !strings.Contains(sources, "user") || !strings.Contains(sources, "project") {
		t.Fatalf("settings sources = %q", sources)
	}
}

func TestUXAppAgentFixtureUsesContextAndCloses(t *testing.T) {
	fixture := ux.Fixture{
		Version: ux.CurrentFixtureVersion,
		Entities: []ux.FixtureEntity{
			{ID: "epic", Kind: "epic", Title: "Agent epic"},
			{ID: "story", Kind: "story", Title: "Agent story", ParentID: "epic"},
			{ID: "task", Kind: "task", Title: "Agent task", ParentID: "story"},
		},
		Configuration: &ux.FixtureConfiguration{User: "agents:\n  alpha:\n    command: fixture-alpha\n"},
	}
	app, err := NewUXApp(context.Background(), fixture, UXAppOptions{TempParent: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	taskID, _ := app.UXEntityID("task")
	storyID, _ := app.UXEntityID("story")
	agents, err := acpclient.AgentsFromConfig(app.Config)
	if err != nil || len(agents) != 1 {
		t.Fatalf("fixture agents = %#v, %v", agents, err)
	}
	config := agents["alpha"]

	start := app.agentFactory(config, "")
	project, updates, closeProject, err := start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := project.Prompt(context.Background(), "project request"); err != nil {
		t.Fatal(err)
	}
	projectUpdate := <-updates
	projectText := projectUpdate.Update.AgentMessageChunk.Content.Text.Text
	if !strings.Contains(projectText, "project request") || strings.Contains(projectText, string(taskID)) {
		t.Fatalf("project context = %q", projectText)
	}
	if err := project.Cancel(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := closeProject(); err != nil {
		t.Fatal(err)
	}

	start = app.agentFactory(config, taskID)
	entity, updates, closeEntity, err := start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entity.Prompt(context.Background(), "inspect entity"); err != nil {
		t.Fatal(err)
	}
	entityUpdate := <-updates
	entityText := entityUpdate.Update.AgentMessageChunk.Content.Text.Text
	for _, wanted := range []string{string(taskID), string(storyID), "Agent task", "inspect entity"} {
		if !strings.Contains(entityText, wanted) {
			t.Errorf("entity context misses %q:\n%s", wanted, entityText)
		}
	}
	if _, err := entity.Prompt(context.Background(), "stream"); err != nil {
		t.Fatal(err)
	}
	if initial := <-updates; !strings.Contains(initial.Update.AgentMessageChunk.Content.Text.Text, "stream") {
		t.Fatalf("initial stream update = %#v", initial)
	}
	if first := <-updates; first.Update.AgentMessageChunk.Content.Text.Text != "first stream chunk" {
		t.Fatalf("first stream update = %#v", first)
	}
	if tool := <-updates; tool.Update.ToolCall == nil || tool.Update.ToolCall.Title != "Read fixture" {
		t.Fatalf("tool update = %#v", tool)
	}
	if second := <-updates; second.Update.AgentMessageChunk.Content.Text.Text != "second stream chunk" {
		t.Fatalf("second stream update = %#v", second)
	}
	if err := closeEntity(); err != nil {
		t.Fatal(err)
	}
}

func TestUXAgentFixtureReconnectsAfterStartupFailure(t *testing.T) {
	fixture := ux.Fixture{
		Version:       ux.CurrentFixtureVersion,
		Entities:      []ux.FixtureEntity{{ID: "epic", Kind: "epic", Title: "Reconnect fixture"}},
		Configuration: &ux.FixtureConfiguration{User: "agents:\n  reconnect:\n    command: fail-start\n"},
	}
	app, err := NewUXApp(context.Background(), fixture, UXAppOptions{TempParent: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	agents, _ := acpclient.AgentsFromConfig(app.Config)
	start := app.agentFactory(agents["reconnect"], "")
	if _, _, _, err := start(context.Background()); err == nil {
		t.Fatal("startup failure was not reported")
	}
	session, updates, closeSession, err := start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := session.Prompt(context.Background(), "after reconnect"); err != nil {
		t.Fatal(err)
	}
	if update := <-updates; !strings.Contains(update.Update.AgentMessageChunk.Content.Text.Text, "after reconnect") {
		t.Fatalf("reconnect update = %#v", update)
	}
	if err := closeSession(); err != nil {
		t.Fatal(err)
	}
}

func TestUXAgentFixturePermissionsUseExplicitDecisions(t *testing.T) {
	fixture := ux.Fixture{
		Version:       ux.CurrentFixtureVersion,
		Entities:      []ux.FixtureEntity{{ID: "epic", Kind: "epic", Title: "Permission fixture"}},
		Configuration: &ux.FixtureConfiguration{User: "agents:\n  secure:\n    command: fixture-secure\n    allow_read: true\n    allow_write: true\n    allow_terminal: true\n"},
	}
	app, err := NewUXApp(context.Background(), fixture, UXAppOptions{TempParent: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	var ui sync.Mutex
	app.queueUpdate = func(update func()) { ui.Lock(); defer ui.Unlock(); update() }
	agents, _ := acpclient.AgentsFromConfig(app.Config)
	start := app.agentFactory(agents["secure"], "")
	session, updates, closeSession, err := start(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = closeSession() }()

	for _, test := range []struct {
		prompt string
		allow  bool
		want   string
		modal  bool
	}{
		{prompt: "permission-read", allow: true, want: "read: allowed", modal: true},
		{prompt: "permission-write", allow: false, want: "permission denied", modal: true},
		{prompt: "permission-terminal", allow: true, want: "terminal: allowed", modal: true},
		{prompt: "permission-escape", want: "escapes project root"},
	} {
		done := make(chan error, 1)
		go func() {
			_, err := session.Prompt(context.Background(), test.prompt)
			done <- err
		}()
		<-updates
		if test.modal {
			modal := waitPermissionModal(t, app)
			if !test.allow {
				modal.SetFocus(1)
			}
			modal.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(primitive tview.Primitive) {
				app.Application.SetFocus(primitive)
			})
		}
		if err := <-done; err != nil {
			t.Fatalf("%s prompt error = %v", test.prompt, err)
		}
		update := <-updates
		if text := update.Update.AgentMessageChunk.Content.Text.Text; !strings.Contains(text, test.want) {
			t.Errorf("%s result = %q, want %q", test.prompt, text, test.want)
		}
	}
}

func TestUXAppLocalePinOverridesConfiguredLocale(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	sourceConfig := config.Default()
	sourceConfig.Values["locale"] = "ru-RU"
	app, err := NewUXApp(context.Background(), testUXFixture(), UXAppOptions{Config: sourceConfig, Locale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.CloseUX() })
	if got := l10n.Locale(); got != "en-US" {
		t.Fatalf("pinned locale = %q, want en-US", got)
	}
}

func TestUXAppLocalePinSurvivesSettingsReload(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	sourceConfig := config.Default()
	sourceConfig.Values["locale"] = "ru-RU"
	driver, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{
		Width: 120, Height: 40, Locale: "en-US", App: UXAppOptions{Config: sourceConfig},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = driver.Close(context.Background()) })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := driver.Perform(ctx, ux.Action{Key: &ux.KeyAction{Key: "s"}}); err != nil {
		t.Fatal(err)
	}
	var applyErr error
	if err := driver.syncWith(ctx, func() { applyErr = driver.App.activeSettings.ApplySession() }); err != nil {
		t.Fatal(err)
	}
	if applyErr != nil {
		t.Fatal(applyErr)
	}
	if got := l10n.Locale(); got != "en-US" {
		t.Fatalf("locale after settings reload = %q, want en-US", got)
	}
	snapshot := takeUXSnapshot(t, driver, ctx)
	if !strings.Contains(snapshot.Status.Text, "applied") {
		t.Fatalf("status rendered with configured locale instead of pinned locale: %q", snapshot.Status.Text)
	}
}

func TestUXDriverSessionLocaleOverridesConfiguredLocale(t *testing.T) {
	previous := l10n.Locale()
	t.Cleanup(func() { _ = l10n.SetLocale(previous) })
	sourceConfig := config.Default()
	sourceConfig.Values["locale"] = "ru-RU"
	driver, err := StartUXDriver(context.Background(), testUXFixture(), UXDriverOptions{
		Width: 120, Height: 40, Locale: "en-US", App: UXAppOptions{Config: sourceConfig},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = driver.Close(context.Background()) })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	snapshot := takeUXSnapshot(t, driver, ctx)
	if strings.Contains(snapshot.Text, "главная") {
		t.Fatalf("snapshot rendered with configured locale instead of pinned locale: %#v", snapshot.Text)
	}
	for _, binding := range snapshot.Bindings {
		if binding.Description == "зависимости" {
			t.Fatalf("binding rendered with configured locale instead of pinned locale: %#v", binding)
		}
	}
	if got := l10n.Locale(); got != "en-US" {
		t.Fatalf("active locale = %q, want en-US", got)
	}
}
