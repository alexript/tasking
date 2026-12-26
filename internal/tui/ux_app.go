package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/theme"
	"github.com/alexript/tasking/internal/ux"
	"gopkg.in/yaml.v3"
)

type UXAppOptions struct {
	Config     *config.Config
	Themes     *theme.Registry
	Session    state.Session
	TempParent string
	// Locale overrides the locale from the loaded configuration for the
	// lifetime of the app; empty keeps the configured locale.
	Locale string
}

func NewUXApp(ctx context.Context, fixture ux.Fixture, options UXAppOptions) (*App, error) {
	if err := fixture.Validate(); err != nil {
		return nil, fmt.Errorf("validate UX fixture: %w", err)
	}
	temporaryRoot, err := os.MkdirTemp(options.TempParent, "tasking-ux-*")
	if err != nil {
		return nil, fmt.Errorf("create UX project: %w", err)
	}
	initialized := false
	defer func() {
		if !initialized {
			_ = os.RemoveAll(temporaryRoot)
		}
	}()
	if _, err := storage.Initialize(temporaryRoot); err != nil {
		return nil, fmt.Errorf("initialize UX project: %w", err)
	}
	researchService, err := service.Open(temporaryRoot)
	if err != nil {
		return nil, fmt.Errorf("open UX project: %w", err)
	}
	sourceConfig := options.Config
	if sourceConfig == nil {
		sourceConfig = config.Default()
	}
	if options.Locale != "" {
		sourceConfig = pinConfigLocale(sourceConfig, options.Locale)
	}
	effectiveConfig := sourceConfig
	var userOverrides map[string]any
	if fixture.Configuration != nil {
		userOverrides, err = decodeUXConfigurationLayer(fixture.Configuration.User)
		if err != nil {
			return nil, fmt.Errorf("decode UX user configuration: %w", err)
		}
		projectOverrides, err := decodeUXConfigurationLayer(fixture.Configuration.Project)
		if err != nil {
			return nil, fmt.Errorf("decode UX project configuration: %w", err)
		}
		if len(projectOverrides) > 0 {
			if _, err := config.Save(config.ScopeProject, temporaryRoot, projectOverrides); err != nil {
				return nil, fmt.Errorf("save UX project configuration: %w", err)
			}
		}
		if userOverrides != nil || projectOverrides != nil {
			effectiveConfig, err = config.LoadIsolatedWithOverrides(sourceConfig, userOverrides, temporaryRoot, nil)
			if err != nil {
				return nil, fmt.Errorf("load UX fixture configuration: %w", err)
			}
		}
	}
	entityIDs, err := materializeUXFixture(ctx, researchService, fixture)
	if err != nil {
		return nil, err
	}
	themes := options.Themes
	if themes == nil {
		paths, err := writeUXFixtureThemes(temporaryRoot, fixture.Themes)
		if err != nil {
			return nil, err
		}
		themes, err = theme.LoadCustom(paths)
		if err != nil {
			return nil, fmt.Errorf("load UX fixture themes: %w", err)
		}
	}
	session := options.Session
	if session.TreeProportion <= 0 {
		session.TreeProportion = 1
	}
	if session.DetailProportion <= 0 {
		session.DetailProportion = 2
	}
	if session.DependencyProportion <= 0 {
		session.DependencyProportion = 1
	}
	app := newAppWithDependencies(researchService, config.LoadOptions{ProjectRoot: temporaryRoot}, appDependencies{
		config: effectiveConfig, themes: themes, session: session,
		loadConfig: func(options config.LoadOptions) (*config.Config, error) {
			return config.LoadIsolatedWithOverrides(sourceConfig, userOverrides, options.ProjectRoot, options.Session)
		},
		saveConfig: func(scope config.Scope, projectRoot string, patch map[string]any) (string, error) {
			if scope != config.ScopeProject {
				return "", fmt.Errorf("user configuration is read-only during UX research")
			}
			return config.Save(scope, projectRoot, patch)
		},
		saveSessionState: func(string, state.Session) error { return nil },
		watcherDisabled:  true,
		researchRoot:     temporaryRoot,
		uxEntityIDs:      entityIDs,
		locale:           options.Locale,
	})
	app.installUXAgentFixture()
	initialized = true
	return app, nil
}

// pinConfigLocale returns a copy of the base configuration whose locale is
// pinned to the given value, so every config load inside the UX session
// (initial load, apply session, save, reset) applies the pinned locale instead
// of the operator's configured one.
func pinConfigLocale(base *config.Config, locale string) *config.Config {
	values := make(map[string]any, len(base.Values))
	for key, value := range base.Values {
		values[key] = value
	}
	sources := make(map[string]string, len(base.Sources))
	for key, value := range base.Sources {
		sources[key] = value
	}
	values["locale"] = locale
	sources["locale"] = "session"
	return &config.Config{Values: values, Sources: sources}
}

func decodeUXConfigurationLayer(content string) (map[string]any, error) {
	if strings.TrimSpace(content) == "" {
		return nil, nil
	}
	var values map[string]any
	if err := yaml.Unmarshal([]byte(content), &values); err != nil || values == nil {
		return nil, fmt.Errorf("expected a YAML mapping")
	}
	return values, nil
}

func writeUXFixtureThemes(root string, definitions []ux.FixtureTheme) ([]string, error) {
	if len(definitions) == 0 {
		return nil, nil
	}
	directory := filepath.Join(root, storage.ProjectDirName, "theme-fixtures")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, fmt.Errorf("create UX theme fixture directory: %w", err)
	}
	paths := make([]string, 0, len(definitions))
	for _, definition := range definitions {
		path := filepath.Join(directory, definition.ID+".yaml")
		if err := os.WriteFile(path, []byte(definition.Content), 0o600); err != nil {
			return nil, fmt.Errorf("write UX theme fixture %q: %w", definition.ID, err)
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func (a *App) UXEntityID(fixtureID string) (domain.ID, bool) {
	id, ok := a.uxEntityIDs[fixtureID]
	return id, ok
}

func (a *App) restartUXSession() error {
	current := a.Session
	current.Selected = string(a.selected)
	if err := state.Save(a.Service.Root(), current); err != nil {
		return fmt.Errorf("save UX session before restart: %w", err)
	}
	restored, err := state.Load(a.Service.Root())
	if err != nil {
		return fmt.Errorf("load UX session during restart: %w", err)
	}
	a.Session = restored
	a.selected = domain.ID(restored.Selected)
	if restored.TreeProportion > 0 {
		a.body.ResizeItem(a.Tree, 0, restored.TreeProportion)
	}
	a.Refresh()
	return nil
}

func (a *App) CloseUX() error {
	a.flushSession()
	if a.researchRoot == "" {
		return nil
	}
	root := a.researchRoot
	if err := os.RemoveAll(root); err != nil {
		return fmt.Errorf("remove UX project: %w", err)
	}
	a.researchRoot = ""
	return nil
}

func materializeUXFixture(ctx context.Context, researchService *service.Service, fixture ux.Fixture) (map[string]domain.ID, error) {
	definitions := make(map[string]ux.FixtureEntity, len(fixture.Entities))
	for _, entity := range fixture.Entities {
		definitions[entity.ID] = entity
	}
	ids := make(map[string]domain.ID, len(fixture.Entities))
	visiting := map[string]bool{}
	var create func(string) error
	create = func(id string) error {
		if _, ok := ids[id]; ok {
			return nil
		}
		if visiting[id] {
			return fmt.Errorf("fixture parent cycle at %q", id)
		}
		visiting[id] = true
		defer delete(visiting, id)
		definition := definitions[id]
		parentID := domain.ID("")
		if definition.ParentID != "" {
			if err := create(definition.ParentID); err != nil {
				return err
			}
			parentID = ids[definition.ParentID]
		}
		priority := int64(definition.Priority)
		created, err := researchService.Create(ctx, service.CreateInput{
			Kind: domain.Kind(definition.Kind), Title: definition.Title, Description: definition.Description,
			Priority: &priority, ParentID: parentID,
		})
		if err != nil {
			return fmt.Errorf("create fixture entity %q: %w", id, err)
		}
		ids[id] = created.ID
		return nil
	}
	for _, definition := range fixture.Entities {
		if err := create(definition.ID); err != nil {
			return nil, err
		}
	}
	for _, definition := range fixture.Entities {
		if definition.State == string(domain.StateDeleted) {
			if err := researchService.Delete(ctx, ids[definition.ID]); err != nil {
				return nil, fmt.Errorf("delete fixture entity %q: %w", definition.ID, err)
			}
		}
	}
	for _, definition := range fixture.Entities {
		if definition.State != string(domain.StateDone) || uxFixtureEntityHidden(definition.ID, definitions) || fixtureHasActiveChildren(definition.ID, fixture.Entities) || !domain.Kind(definition.Kind).CanHaveDependencies() {
			continue
		}
		if err := researchService.Complete(ctx, ids[definition.ID]); err != nil {
			return nil, fmt.Errorf("complete fixture entity %q: %w", definition.ID, err)
		}
	}
	for _, definition := range fixture.Entities {
		if len(definition.DependsOn) == 0 {
			continue
		}
		dependencies := make([]domain.ID, 0, len(definition.DependsOn))
		for _, dependencyID := range definition.DependsOn {
			dependencies = append(dependencies, ids[dependencyID])
		}
		if err := researchService.SetDependencies(ctx, ids[definition.ID], dependencies); err != nil {
			return nil, fmt.Errorf("set fixture dependencies for %q: %w", definition.ID, err)
		}
	}
	entities := researchService.Entities()
	for _, definition := range fixture.Entities {
		if definition.State == "" || (definition.State != string(domain.StateDeleted) && uxFixtureEntityHidden(definition.ID, definitions)) {
			continue
		}
		actual := domain.EntityState(entities, ids[definition.ID])
		if string(actual) != definition.State {
			return nil, fmt.Errorf("fixture entity %q state = %s, want %s", definition.ID, actual, definition.State)
		}
	}
	timestampsChanged := false
	for _, definition := range fixture.Entities {
		if definition.CreatedAt == nil && definition.UpdatedAt == nil && definition.CompletedAt == nil {
			continue
		}
		entity, err := researchService.Get(ids[definition.ID])
		if err != nil {
			return nil, fmt.Errorf("load fixture entity %q timestamps: %w", definition.ID, err)
		}
		if definition.CreatedAt != nil {
			entity.CreatedAt = definition.CreatedAt.UTC()
		}
		if definition.UpdatedAt != nil {
			entity.UpdatedAt = definition.UpdatedAt.UTC()
		}
		if definition.CompletedAt != nil {
			completedAt := definition.CompletedAt.UTC()
			entity.CompletedAt = &completedAt
		}
		if _, err := storage.WriteEntityAtomic(researchService.Root(), entity, nil); err != nil {
			return nil, fmt.Errorf("write fixture entity %q timestamps: %w", definition.ID, err)
		}
		timestampsChanged = true
	}
	if timestampsChanged {
		if err := researchService.Reload(); err != nil {
			return nil, fmt.Errorf("reload fixture timestamps: %w", err)
		}
	}
	for _, definition := range fixture.Documents {
		if _, err := researchService.CreateDocument(ctx, service.DocumentCreateInput{
			EntityID: ids[definition.EntityID], Title: definition.Title, Content: definition.Content,
		}); err != nil {
			return nil, fmt.Errorf("create fixture document %q: %w", definition.ID, err)
		}
	}
	return ids, nil
}

func uxFixtureEntityHidden(id string, definitions map[string]ux.FixtureEntity) bool {
	entity := definitions[id]
	if entity.State == string(domain.StateDeleted) {
		return true
	}
	return entity.ParentID != "" && uxFixtureEntityHidden(entity.ParentID, definitions)
}

func fixtureHasActiveChildren(id string, entities []ux.FixtureEntity) bool {
	for _, candidate := range entities {
		if candidate.ParentID == id && candidate.State != string(domain.StateDeleted) {
			return true
		}
	}
	return false
}
