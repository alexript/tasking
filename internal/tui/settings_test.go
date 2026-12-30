package tui

import (
	"errors"
	"fmt"
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"gopkg.in/yaml.v3"
)

func TestSettingsScopesSourcesAndReset(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root+"/user")
	t.Setenv("XDG_CONFIG_DIRS", root+"/system")
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	settings.Scope.SetCurrentOption(0)
	selectSettingsTheme(t, settings, "dark")
	settings.SearchSort.SetText("priority")
	settings.SearchLimit.SetText("2")
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("theme") != "dark" || loaded.Source("theme") != "user" || mustSettingsInt(t, loaded, "search.limit") != 2 {
		t.Fatalf("user settings = %#v", loaded.Values)
	}

	settings.Scope.SetCurrentOption(1)
	selectSettingsTheme(t, settings, "catppuccin-mocha")
	settings.SearchGroup.SetText("kind")
	settings.Agents.SetText("test:\n  command: agent\n  args: [run]\n", true)
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	loaded, _ = config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if loaded.String("theme") != "catppuccin-mocha" || loaded.Source("theme") != "project" || loaded.String("search.sort") != "priority" {
		t.Fatalf("project settings = %#v", loaded.Values)
	}
	if !strings.Contains(settings.Sources.GetText(true), "source: project") {
		t.Fatalf("sources = %q", settings.Sources.GetText(true))
	}
	settings.ResetKey.SetCurrentOption(0)
	if err := settings.Reset(); err != nil {
		t.Fatal(err)
	}
	loaded, _ = config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if loaded.String("theme") != "dark" || loaded.String("search.group") != "kind" {
		t.Fatalf("settings after reset = %#v", loaded.Values)
	}
	settings.Close()
}

func TestProjectSettingsSaveOnlyChangedOverrides(t *testing.T) {
	app, _ := newTestApp(t)
	systemDirectory := filepath.Join(os.Getenv("XDG_CONFIG_DIRS"), "tasking")
	if err := os.MkdirAll(systemDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	systemData, _ := yaml.Marshal(map[string]any{"nerdfont": "never", "scrollbars": false})
	if err := os.WriteFile(filepath.Join(systemDirectory, storage.ConfigFileName), systemData, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Save(config.ScopeUser, "", map[string]any{
		"search":           map[string]any{"sort": "priority"},
		"default_priority": map[string]any{"task": 7},
		"agents":           map[string]any{"inherited": map[string]any{"command": "agent"}},
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	app.Config = loaded
	settings := app.ShowSettings()
	settings.Scope.SetCurrentOption(1)
	selectSettingsTheme(t, settings, "dark")
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	projectPath := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.ConfigFileName)
	projectValues := readProjectSettings(t, projectPath)
	for _, key := range []string{"nerdfont", "scrollbars", "search", "default_priority", "agents", "keys"} {
		if _, exists := projectValues[key]; exists {
			t.Fatalf("inherited key %q was written to project config: %#v", key, projectValues)
		}
	}
	loaded, err = config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("theme") != "dark" || loaded.String("search.sort") != "priority" ||
		mustSettingsInt(t, loaded, "default_priority.task") != 7 || loaded.Bool("scrollbars") || loaded.Source("scrollbars") != "system" {
		t.Fatalf("effective settings = %#v, sources = %#v", loaded.Values, loaded.Sources)
	}

	settings.SearchGroup.SetText("kind")
	settings.DefaultPriorities[domain.KindBug].SetText("5")
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	projectValues = readProjectSettings(t, projectPath)
	search := projectValues["search"].(map[string]any)
	priorities := projectValues["default_priority"].(map[string]any)
	if search["group"] != "kind" || search["sort"] != nil || priorities["bug"] != 5 || len(priorities) != 1 {
		t.Fatalf("nested project overrides = %#v", projectValues)
	}
	settings.Close()
}

func TestUserSettingsSaveOnlyChangedOverrides(t *testing.T) {
	app, _ := newTestApp(t)
	systemDirectory := filepath.Join(os.Getenv("XDG_CONFIG_DIRS"), "tasking")
	if err := os.MkdirAll(systemDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(systemDirectory, storage.ConfigFileName), []byte("nerdfont: never\nscrollbars: false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Save(config.ScopeProject, app.Service.Root(), map[string]any{
		"theme": "dark", "search": map[string]any{"group": "kind"},
	}); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	app.Config = loaded
	settings := app.ShowSettings()
	settings.Scope.SetCurrentOption(0)
	selectSettingsTheme(t, settings, "light")
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	userPath := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tasking", storage.ConfigFileName)
	userValues := readProjectSettings(t, userPath)
	if userValues["theme"] != "light" || len(userValues) != 1 {
		t.Fatalf("user settings contain inherited values: %#v", userValues)
	}
	if err := config.ResetProjectOverride(app.Service.Root(), "theme"); err != nil {
		t.Fatal(err)
	}
	loaded, err = config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.String("theme") != "light" || loaded.String("nerdfont") != "never" || loaded.String("search.group") != "kind" {
		t.Fatalf("effective settings = %#v", loaded.Values)
	}
	settings.Close()
}

func readProjectSettings(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]any{}
	if err := yaml.Unmarshal(data, &values); err != nil {
		t.Fatal(err)
	}
	return values
}

func TestChangedValuesDetectsDeletions(t *testing.T) {
	current := map[string]any{
		"theme":  "dark",
		"keys":   map[string]any{},
		"agents": map[string]any{"b": map[string]any{"command": "agent-b"}},
	}
	initial := map[string]any{
		"theme":  "dark",
		"keys":   map[string]any{"search": "ctrl+f"},
		"agents": map[string]any{"a": map[string]any{"command": "agent-a"}, "b": map[string]any{"command": "agent-b"}},
	}
	patch := changedValues(current, initial)
	agents, ok := patch["agents"].(map[string]any)
	if !ok {
		t.Fatalf("agents patch = %#v", patch["agents"])
	}
	if value, exists := agents["a"]; !exists || value != nil {
		t.Fatalf("deleted agent not marked for deletion: %#v", agents)
	}
	if _, exists := agents["b"]; exists {
		t.Fatalf("unchanged agent included in patch: %#v", agents)
	}
	if value, exists := patch["keys"]; !exists || value != nil {
		t.Fatalf("emptied map not marked for deletion: %#v", patch["keys"])
	}
	if _, exists := patch["theme"]; exists {
		t.Fatalf("unchanged value included in patch: %#v", patch)
	}
}

func TestSessionValuesTreatNilAsDelete(t *testing.T) {
	base := map[string]any{
		"theme":  "dark",
		"agents": map[string]any{"a": map[string]any{"command": "agent-a"}, "b": map[string]any{"command": "agent-b"}},
	}
	merged := mergeSessionValues(base, map[string]any{
		"theme":  nil,
		"agents": map[string]any{"a": nil, "b": map[string]any{"command": "agent-b2"}},
	})
	if _, exists := merged["theme"]; exists {
		t.Fatalf("nil patch value survived: %#v", merged)
	}
	agents := merged["agents"].(map[string]any)
	if _, exists := agents["a"]; exists {
		t.Fatalf("deleted agent survived in session: %#v", merged)
	}
	if agents["b"].(map[string]any)["command"] != "agent-b2" {
		t.Fatalf("session patch = %#v", merged)
	}
	removed := removeSessionValues(map[string]any{"theme": "dark"}, map[string]any{"theme": nil})
	if len(removed) != 0 {
		t.Fatalf("nil patch value was not removed: %#v", removed)
	}
}

func TestSettingsApplySessionDoesNotWriteFiles(t *testing.T) {
	app, _ := newTestApp(t)
	projectPath := filepath.Join(app.Service.Root(), storage.ProjectDirName, storage.ConfigFileName)
	before, err := os.ReadFile(projectPath)
	if err != nil {
		t.Fatal(err)
	}
	settings := app.ShowSettings()
	selectSettingsTheme(t, settings, "dark")
	settings.SearchSort.SetText("priority")
	if err := settings.ApplySession(); err != nil {
		t.Fatal(err)
	}
	if app.Config.String("theme") != "dark" || app.Config.Source("theme") != "session" ||
		app.Config.String("search.sort") != "priority" || app.Config.Source("search.sort") != "session" {
		t.Fatalf("session config = %#v, sources = %#v", app.Config.Values, app.Config.Sources)
	}
	if !strings.Contains(app.Status.GetText(true), "temporary") {
		t.Fatalf("status = %q", app.Status.GetText(true))
	}
	after, _ := os.ReadFile(projectPath)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("session settings changed project configuration")
	}
	userPath := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tasking", storage.ConfigFileName)
	if _, err := os.Stat(userPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("session settings wrote user configuration: %v", err)
	}
	reopened := New(app.Service)
	cleanupTestApp(t, reopened)
	if reopened.Config.String("theme") != "default" || reopened.Config.String("search.sort") != "relevance" {
		t.Fatalf("temporary settings survived restart: %#v", reopened.Config.Values)
	}
	settings.Close()
}

func TestSettingsReloadPreservesTransientLayers(t *testing.T) {
	base, _ := newTestApp(t)
	if _, err := config.Save(config.ScopeProject, base.Service.Root(), map[string]any{"theme": "dark"}); err != nil {
		t.Fatal(err)
	}
	app := NewWithOptions(base.Service, config.LoadOptions{
		CLI: map[string]any{"theme": "light"}, Session: map[string]any{"nerdfont": "never"},
	})
	cleanupTestApp(t, app)
	settings := app.ShowSettings()
	settings.Scope.SetCurrentOption(0)
	settings.SearchSort.SetText("priority")
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	if app.Config.String("theme") != "light" || app.Config.Source("theme") != "cli" || app.Config.String("nerdfont") != "never" || app.Config.Source("nerdfont") != "session" {
		t.Fatalf("reloaded config = %#v, sources = %#v", app.Config.Values, app.Config.Sources)
	}
	if app.Config.String("search.sort") != "priority" || app.Config.Source("search.sort") != "user" {
		t.Fatalf("saved user setting = %#v", app.Config.Values)
	}
	settings.Close()
}

func TestSettingsValidateSearchPreferences(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	defer settings.Close()
	for _, test := range []struct {
		name  string
		apply func()
	}{
		{name: "sort", apply: func() { settings.SearchSort.SetText("banana") }},
		{name: "group", apply: func() { settings.SearchGroup.SetText("banana") }},
		{name: "negative limit", apply: func() { settings.SearchLimit.SetText("-1") }},
		{name: "non-numeric limit", apply: func() { settings.SearchLimit.SetText("banana") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			settings.SearchSort.SetText("relevance")
			settings.SearchGroup.SetText("none")
			settings.SearchLimit.SetText("100")
			test.apply()
			if err := settings.Save(); err == nil {
				t.Fatal("invalid search preference was accepted")
			}
		})
	}
}

func TestSettingsRejectsInvalidAgentsYAML(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root+"/user")
	t.Setenv("XDG_CONFIG_DIRS", root+"/system")
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	settings.Agents.SetText("[invalid", true)
	if err := settings.Save(); err == nil {
		t.Fatal("invalid agents YAML accepted")
	}
	settings.Close()
}

func TestDefaultPrioritySettingsAndCreateForm(t *testing.T) {
	app, task := newTestApp(t)
	form := app.ShowCreate(domain.KindSubtask, task.ID)
	if got := form.priority.GetText(); got != "20" {
		t.Fatalf("built-in default priority = %q", got)
	}
	form.cancel()

	settings := app.ShowSettings()
	settings.Scope.SetCurrentOption(0)
	settings.DefaultPriorities[domain.KindSubtask].SetText("5")
	settings.DefaultPriorities[domain.KindBug].SetText("9")
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	settings.Close()

	form = app.ShowCreate(domain.KindSubtask, task.ID)
	if got := form.priority.GetText(); got != "5" {
		t.Fatalf("configured subtask priority = %q", got)
	}
	form.kind.SetCurrentOption(kindIndex(domain.KindBug))
	if got := form.priority.GetText(); got != "9" {
		t.Fatalf("configured bug priority = %q", got)
	}
	form.title.SetText("Configured priority")
	if err := form.save(); err != nil {
		t.Fatal(err)
	}
	entity, err := app.Service.Get(app.selected)
	if err != nil {
		t.Fatal(err)
	}
	if entity.Kind != domain.KindBug || entity.Priority != 9 {
		t.Fatalf("created entity = %#v", entity)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil {
		t.Fatal(err)
	}
	if mustSettingsInt(t, loaded, "default_priority.subtask") != 5 || mustSettingsInt(t, loaded, "default_priority.bug") != 9 || loaded.Source("default_priority.bug") != "user" {
		t.Fatalf("saved priorities = %#v", loaded.Values)
	}
}

func TestSettingsRejectsInvalidDefaultPriority(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	settings.DefaultPriorities[domain.KindTask].SetText("-1")
	if err := settings.Save(); err == nil {
		t.Fatal("negative default priority accepted")
	}
	settings.Close()
}

func TestCustomThemeSelectionPersistsAcrossRuns(t *testing.T) {
	previousStyles := tview.Styles
	t.Cleanup(func() { tview.Styles = previousStyles })
	app, _ := newTestApp(t)
	path := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "tasking", "themes", "personal.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	definition := "name: personal\nlabel: Personal [night]\nprimitive-background: '#010203'\naccent: '#a1b2c3'\nhighlight: '#f0c060'\n"
	if err := os.WriteFile(path, []byte(definition), 0o600); err != nil {
		t.Fatal(err)
	}
	registry, err := theme.Load()
	if err != nil {
		t.Fatal(err)
	}
	app.Themes = registry
	app.ApplyPreferences()
	settings := app.ShowSettings()
	if settings.Theme.GetOptionCount() != 8 {
		t.Fatalf("theme option count = %d", settings.Theme.GetOptionCount())
	}
	selectSettingsTheme(t, settings, "personal")
	_, label := settings.Theme.GetCurrentOption()
	if !strings.Contains(label, "Personal") {
		t.Fatalf("selected label = %q", label)
	}

	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	simulation.SetSize(140, 40)
	settings.Layout.SetRect(0, 0, 140, 40)
	settings.Layout.Draw(simulation)
	simulation.Show()
	if content := simulationText(simulation, 140, 40); !strings.Contains(content, "Personal") || !strings.Contains(content, "Theme:") {
		t.Fatalf("settings screen does not show theme selection:\n%s", content)
	}
	if err := settings.Save(); err != nil {
		t.Fatal(err)
	}
	if app.Config.String("theme") != "personal" || app.ColorTheme.Accent != tcell.GetColor("#a1b2c3") || tview.Styles.PrimitiveBackgroundColor != tcell.GetColor("#010203") {
		t.Fatalf("custom theme was not applied: %#v", app.ColorTheme)
	}
	loaded, err := config.Load(config.LoadOptions{ProjectRoot: app.Service.Root()})
	if err != nil || loaded.String("theme") != "personal" || loaded.Source("theme") != "user" {
		t.Fatalf("saved theme = %#v, error = %v", loaded.Values, err)
	}
	settings.Close()

	reopenedService, err := service.Open(app.Service.Root())
	if err != nil {
		t.Fatal(err)
	}
	reopened := New(reopenedService)
	cleanupTestApp(t, reopened)
	if reopened.Config.String("theme") != "personal" || reopened.ColorTheme.Accent != tcell.GetColor("#a1b2c3") || reopened.ColorTheme.Highlight != tcell.GetColor("#f0c060") {
		t.Fatalf("reopened theme = %#v", reopened.ColorTheme)
	}
}

func TestSettingsFormVerticalScrollbar(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	defer settings.Close()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 24)
	settings.Layout.SetRect(0, 0, 80, 24)
	settings.Layout.Draw(screen)
	screen.Show()
	offset, thumbHeight, visible := settings.formPanel.verticalScrollbar()
	if !visible || offset != 0 || thumbHeight <= 0 {
		t.Fatalf("initial settings scrollbar = offset %d, size %d, visible %t", offset, thumbHeight, visible)
	}
	x, _, width, _ := settings.formPanel.GetRect()
	_, innerY, _, _ := settings.formPanel.GetInnerRect()
	barX := x + width - 2
	if char, _, _, _ := screen.GetContent(barX, innerY); char != '┃' {
		t.Fatalf("initial scrollbar rune = %q", char)
	}
	_, _, scopeWidth, _ := settings.Scope.GetRect()
	scopeX, _, _, _ := settings.Scope.GetRect()
	if scopeX+scopeWidth > barX {
		t.Fatalf("scope overlaps scrollbar: right = %d, bar = %d", scopeX+scopeWidth, barX)
	}

	app.Application.SetFocus(settings.ResetKey)
	settings.Layout.Draw(screen)
	scrolledOffset, _, visible := settings.formPanel.verticalScrollbar()
	if !visible || scrolledOffset == 0 {
		t.Fatalf("scrollbar did not follow focus: offset %d, visible %t", scrolledOffset, visible)
	}

	screen.SetSize(120, 200)
	settings.Layout.SetRect(0, 0, 120, 200)
	settings.Layout.Draw(screen)
	if _, _, visible := settings.formPanel.verticalScrollbar(); visible {
		t.Fatal("scrollbar is visible when all settings fit")
	}
	screen.SetSize(80, 24)
	settings.Layout.SetRect(0, 0, 80, 24)
	app.Config.Values["scrollbars"] = false
	app.ApplyPreferences()
	screen.Clear()
	settings.Layout.Draw(screen)
	if _, _, visible := settings.formPanel.verticalScrollbar(); visible {
		t.Fatal("scrollbar is visible with scrollbars=false")
	}
	if char, _, _, _ := screen.GetContent(barX, innerY); char == '┃' {
		t.Fatal("disabled scrollbar was drawn")
	}
}

func TestSettingsItemsHaveNoVerticalPadding(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, _ := newTestApp(t)
			settings := app.ShowSettings()
			defer settings.Close()
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(size.width, size.height)
			settings.Layout.SetRect(0, 0, size.width, size.height)
			settings.Layout.Draw(screen)
			screen.Show()

			for _, items := range [][2]tview.FormItem{
				{settings.Scope, settings.Locale},
				{settings.Locale, settings.Theme},
				{settings.SearchSort, settings.SearchGroup},
				{settings.SearchGroup, settings.SearchLimit},
				{settings.GitTemplates, settings.AgentsList},
				{settings.AgentsList, settings.Keys},
				{settings.Keys, settings.ResetKey},
			} {
				_, firstY, _, firstHeight := items[0].GetRect()
				_, secondY, _, _ := items[1].GetRect()
				if secondY != firstY+firstHeight {
					t.Fatalf("items have vertical padding: first y=%d h=%d, second y=%d", firstY, firstHeight, secondY)
				}
			}
			for index := 0; index < settings.Form.GetFormItemCount(); index++ {
				_, _, _, height := settings.Form.GetFormItem(index).GetRect()
				if height == 0 {
					t.Fatalf("form item %d became inaccessible", index)
				}
			}
			for _, button := range settings.buttons() {
				_, y, _, height := button.GetRect()
				if y != size.height-1 || height != 1 {
					t.Fatalf("fixed button %q rect y=%d h=%d", button.GetLabel(), y, height)
				}
			}
		})
	}
}

func TestSettingsButtonsStayVisible(t *testing.T) {
	for _, size := range []struct {
		width  int
		height int
	}{{width: 120, height: 40}, {width: 80, height: 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, _ := newTestApp(t)
			settings := app.ShowSettings()
			defer settings.Close()
			screen := tcell.NewSimulationScreen("UTF-8")
			if err := screen.Init(); err != nil {
				t.Fatal(err)
			}
			defer screen.Fini()
			screen.SetSize(size.width, size.height)
			settings.Layout.SetRect(0, 0, size.width, size.height)
			settings.Layout.Draw(screen)
			screen.Show()

			if settings.Form.GetButtonCount() != 0 || settings.ButtonBar.GetButtonCount() != 5 {
				t.Fatalf("form buttons = %d, fixed buttons = %d", settings.Form.GetButtonCount(), settings.ButtonBar.GetButtonCount())
			}
			content := simulationText(screen, size.width, size.height)
			for _, button := range []*tview.Button{settings.saveButton, settings.applySessionButton, settings.resetButton, settings.cancelButton, settings.previewButton} {
				_, y, width, height := button.GetRect()
				if width == 0 || height != 1 || y != size.height-1 {
					t.Fatalf("button %q rect = y %d, width %d, height %d", button.GetLabel(), y, width, height)
				}
				if !strings.Contains(content, button.GetLabel()) {
					t.Fatalf("button %q is not visible:\n%s", button.GetLabel(), content)
				}
			}
		})
	}
}

func TestSettingsButtonsKeyboardAndMouseRealEventLoop(t *testing.T) {
	app, _ := newTestApp(t)
	settings := app.ShowSettings()
	selectSettingsTheme(t, settings, "dark")
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 24)
	app.Application.SetScreen(screen)
	runDone := make(chan error, 1)
	go func() { runDone <- app.Run() }()
	defer func() {
		app.Application.Stop()
		if err := <-runDone; err != nil {
			t.Fatal(err)
		}
	}()

	focused := func() tview.Primitive {
		result := make(chan tview.Primitive, 1)
		app.Application.QueueUpdateDraw(func() { result <- app.Application.GetFocus() })
		return <-result
	}
	within := func(check func() bool, message string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if check() {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal(message)
	}
	waitFocus := func(wanted tview.Primitive) {
		t.Helper()
		within(func() bool { return baseFormPrimitive(focused()) == wanted }, "focus did not reach the expected settings control")
	}
	click := func(button *tview.Button) {
		t.Helper()
		type rectangle struct{ x, y, width, height int }
		rect := make(chan rectangle, 1)
		app.Application.QueueUpdateDraw(func() {
			x, y, width, height := button.GetRect()
			rect <- rectangle{x: x, y: y, width: width, height: height}
		})
		bounds := <-rect
		screen.InjectMouse(bounds.x+bounds.width/2, bounds.y+bounds.height/2, tcell.ButtonPrimary, tcell.ModNone)
		screen.InjectMouse(bounds.x+bounds.width/2, bounds.y+bounds.height/2, tcell.ButtonNone, tcell.ModNone)
	}
	configuredTheme := func() string {
		result := make(chan string, 1)
		app.Application.QueueUpdateDraw(func() { result <- app.Config.String("theme") })
		return <-result
	}
	settingsOpen := func() bool {
		result := make(chan bool, 1)
		app.Application.QueueUpdateDraw(func() { result <- app.activeSettings != nil })
		return <-result
	}

	waitFocus(settings.Scope)
	screen.InjectKey(tcell.KeyBacktab, 0, tcell.ModNone)
	waitFocus(settings.previewButton)
	for _, wanted := range []tview.Primitive{settings.cancelButton, settings.resetButton, settings.applySessionButton, settings.saveButton} {
		screen.InjectKey(tcell.KeyBacktab, 0, tcell.ModNone)
		waitFocus(wanted)
	}
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	within(func() bool { return configuredTheme() == "dark" }, "Save was not activated from the keyboard")

	app.Application.QueueUpdateDraw(func() { app.Application.SetFocus(settings.ResetKey) })
	screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	waitFocus(settings.saveButton)
	screen.InjectKey(tcell.KeyUp, 0, tcell.ModNone)
	waitFocus(settings.ResetKey)
	screen.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
	waitFocus(settings.saveButton)
	screen.InjectKey(tcell.KeyBacktab, 0, tcell.ModNone)
	waitFocus(settings.ResetKey)

	click(settings.cancelButton)
	within(func() bool { return !settingsOpen() }, "Cancel was not activated by the mouse:\n"+simulationText(screen, 80, 24))

	app.Application.QueueUpdateDraw(func() { settings = app.ShowSettings() })
	waitFocus(settings.Scope)
	click(settings.saveButton)
	within(func() bool { return configuredTheme() == "dark" }, "Save was not activated by the mouse")

	for range 3 {
		screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	}
	waitFocus(settings.cancelButton)
	screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	within(func() bool { return !settingsOpen() }, "Cancel was not activated from the keyboard")
}

func selectSettingsTheme(t *testing.T, settings *SettingsScreen, name string) {
	t.Helper()
	for index, available := range settings.themes {
		if available.Name == name {
			settings.Theme.SetCurrentOption(index)
			return
		}
	}
	t.Fatalf("theme %q is not available", name)
}

func mustSettingsInt(t *testing.T, cfg *config.Config, key string) int {
	t.Helper()
	value, err := cfg.Int(key)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
