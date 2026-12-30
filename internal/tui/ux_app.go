package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/theme"
	"github.com/alexript/tasking/internal/ux"
	"gopkg.in/yaml.v3"
)

type UXAppOptions struct {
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
	temporaryRoot, researchService, err := createUXProject(options.TempParent)
	if err != nil {
		return nil, err
	}
	initialized := false
	defer func() {
		if !initialized {
			_ = os.RemoveAll(temporaryRoot)
		}
	}()
	sourceConfig, effectiveConfig, userOverrides, err := loadUXFixtureConfig(temporaryRoot, fixture, options)
	if err != nil {
		return nil, err
	}
	entityIDs, err := materializeUXFixture(ctx, researchService, fixture)
	if err != nil {
		return nil, err
	}
	themes, err := loadUXFixtureThemes(temporaryRoot, fixture.Themes, options.Themes)
	if err != nil {
		return nil, err
	}
	session := normalizeUXSession(options.Session)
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
	app.uxFixtureEntities = append([]ux.FixtureEntity(nil), fixture.Entities...)
	app.uxFixtureDocuments = append([]ux.FixtureDocument(nil), fixture.Documents...)
	app.installUXAgentFixture()
	initialized = true
	return app, nil
}

// createUXProject creates a temporary project directory, initializes Tasking
// storage in it, and opens the research service on it.
func createUXProject(tempParent string) (string, *service.Service, error) {
	temporaryRoot, err := os.MkdirTemp(tempParent, "tasking-ux-*")
	if err != nil {
		return "", nil, fmt.Errorf("create UX project: %w", err)
	}
	if _, err := storage.Initialize(temporaryRoot); err != nil {
		return temporaryRoot, nil, fmt.Errorf("initialize UX project: %w", err)
	}
	researchService, err := service.Open(temporaryRoot)
	if err != nil {
		return temporaryRoot, nil, fmt.Errorf("open UX project: %w", err)
	}
	researchService.SetGroupStore(state.NewGroupStoreAt(filepath.Join(temporaryRoot, ".ux-groups")))
	return temporaryRoot, researchService, nil
}

// loadUXFixtureConfig resolves the effective configuration for the UX
// session on top of a deterministic base (config defaults with pinned locale
// and nerdfont) so host XDG and server configuration never leak in. Fixture
// user and project configuration layers are applied over that base.
func loadUXFixtureConfig(root string, fixture ux.Fixture, options UXAppOptions) (*config.Config, *config.Config, map[string]any, error) {
	locale := options.Locale
	if locale == "" {
		locale = l10n.DefaultLocale
	}
	sourceConfig := pinUXBaseConfig(config.Default(), locale)
	effectiveConfig := sourceConfig
	var userOverrides map[string]any
	if fixture.Configuration != nil {
		var err error
		userOverrides, err = decodeUXConfigurationLayer(fixture.Configuration.User)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("decode UX user configuration: %w", err)
		}
		projectOverrides, err := decodeUXConfigurationLayer(fixture.Configuration.Project)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("decode UX project configuration: %w", err)
		}
		if len(projectOverrides) > 0 {
			if _, err := config.Save(config.ScopeProject, root, projectOverrides); err != nil {
				return nil, nil, nil, fmt.Errorf("save UX project configuration: %w", err)
			}
		}
		if userOverrides != nil || projectOverrides != nil {
			effectiveConfig, err = config.LoadIsolatedWithOverrides(sourceConfig, userOverrides, root, nil)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("load UX fixture configuration: %w", err)
			}
		}
	}
	return sourceConfig, effectiveConfig, userOverrides, nil
}

// loadUXFixtureThemes returns the given theme registry, or — when none was
// provided — writes the fixture theme files into the temporary project and
// loads them as a custom registry.
func loadUXFixtureThemes(root string, definitions []ux.FixtureTheme, registry *theme.Registry) (*theme.Registry, error) {
	if registry != nil {
		return registry, nil
	}
	paths, err := writeUXFixtureThemes(root, definitions)
	if err != nil {
		return nil, err
	}
	themes, err := theme.LoadCustom(paths)
	if err != nil {
		return nil, fmt.Errorf("load UX fixture themes: %w", err)
	}
	return themes, nil
}

// normalizeUXSession fills non-positive layout proportions with the defaults
// used by the UX app.
func normalizeUXSession(session state.Session) state.Session {
	if session.TreeProportion <= 0 {
		session.TreeProportion = 1
	}
	if session.DetailProportion <= 0 {
		session.DetailProportion = 2
	}
	if session.DependencyProportion <= 0 {
		session.DependencyProportion = 1
	}
	return session
}

// pinUXBaseConfig returns a copy of the base configuration whose locale and
// nerdfont mode are pinned, so every config load inside the UX session (initial
// load, apply session, save, reset) applies them regardless of operator
// configuration, locale environment, or NERDFONT environment variable.
func pinUXBaseConfig(base *config.Config, locale string) *config.Config {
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
	values["nerdfont"] = "never"
	sources["nerdfont"] = "default"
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
	a.sessionMu.Lock()
	current := a.Session
	current.Selected = string(a.selected)
	a.sessionMu.Unlock()
	if err := state.Save(a.Service.Root(), current); err != nil {
		return fmt.Errorf("save UX session before restart: %w", err)
	}
	restored, err := state.Load(a.Service.Root())
	if err != nil {
		return fmt.Errorf("load UX session during restart: %w", err)
	}
	a.sessionMu.Lock()
	a.Session = restored
	a.sessionMu.Unlock()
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
	_ = os.Remove(state.Path(root))
	_ = os.Remove(state.ProjectDirectory(root))
	if err := os.RemoveAll(root); err != nil {
		return fmt.Errorf("remove UX project: %w", err)
	}
	a.researchRoot = ""
	return nil
}

// uxFixtureMaterializer walks a UX fixture and applies it to a research
// service: it creates the entities in parent-first order, applies their target
// states, wires dependencies, verifies the resulting states, fixes up
// timestamps, and creates the fixture documents.
type uxFixtureMaterializer struct {
	service     *service.Service
	fixture     ux.Fixture
	definitions map[string]ux.FixtureEntity
	ids         map[string]domain.ID
	visiting    map[string]bool
}

func materializeUXFixture(ctx context.Context, researchService *service.Service, fixture ux.Fixture) (map[string]domain.ID, error) {
	materializer := newUXFixtureMaterializer(researchService, fixture)
	if err := materializer.createEntities(ctx); err != nil {
		return nil, err
	}
	if err := materializer.deleteMarkedEntities(ctx); err != nil {
		return nil, err
	}
	if err := materializer.completeDoneEntities(ctx); err != nil {
		return nil, err
	}
	if err := materializer.setEntityDependencies(ctx); err != nil {
		return nil, err
	}
	if err := materializer.verifyEntityStates(); err != nil {
		return nil, err
	}
	if err := materializer.applyEntityTimestamps(); err != nil {
		return nil, err
	}
	if err := materializer.createDocuments(ctx); err != nil {
		return nil, err
	}
	return materializer.ids, nil
}

func newUXFixtureMaterializer(researchService *service.Service, fixture ux.Fixture) *uxFixtureMaterializer {
	definitions := make(map[string]ux.FixtureEntity, len(fixture.Entities))
	for _, entity := range fixture.Entities {
		definitions[entity.ID] = entity
	}
	return &uxFixtureMaterializer{
		service:     researchService,
		fixture:     fixture,
		definitions: definitions,
		ids:         make(map[string]domain.ID, len(fixture.Entities)),
		visiting:    map[string]bool{},
	}
}

// createEntities creates every fixture entity, parents before their children,
// so the created IDs are known when children are created.
func (m *uxFixtureMaterializer) createEntities(ctx context.Context) error {
	for _, definition := range m.fixture.Entities {
		if err := m.create(ctx, definition.ID); err != nil {
			return err
		}
	}
	return nil
}

func (m *uxFixtureMaterializer) create(ctx context.Context, id string) error {
	if _, ok := m.ids[id]; ok {
		return nil
	}
	if m.visiting[id] {
		return fmt.Errorf("fixture parent cycle at %q", id)
	}
	m.visiting[id] = true
	defer delete(m.visiting, id)
	definition := m.definitions[id]
	parentID := domain.ID("")
	if definition.ParentID != "" {
		if err := m.create(ctx, definition.ParentID); err != nil {
			return err
		}
		parentID = m.ids[definition.ParentID]
	}
	priority := int64(definition.Priority)
	created, err := m.service.Create(ctx, service.CreateInput{
		Kind: domain.Kind(definition.Kind), Title: definition.Title, Description: definition.Description,
		Priority: &priority, ParentID: parentID,
	})
	if err != nil {
		return fmt.Errorf("create fixture entity %q: %w", id, err)
	}
	m.ids[id] = created.ID
	return nil
}

// deleteMarkedEntities soft-deletes the entities whose target state is
// deleted; their descendants are hidden by the state rules.
func (m *uxFixtureMaterializer) deleteMarkedEntities(ctx context.Context) error {
	for _, definition := range m.fixture.Entities {
		if definition.State == string(domain.StateDeleted) {
			if err := m.service.Delete(ctx, m.ids[definition.ID]); err != nil {
				return fmt.Errorf("delete fixture entity %q: %w", definition.ID, err)
			}
		}
	}
	return nil
}

// completeDoneEntities completes the entities whose target state is done,
// except hidden ones, ones with active children, and kinds that cannot
// complete.
func (m *uxFixtureMaterializer) completeDoneEntities(ctx context.Context) error {
	for _, definition := range m.fixture.Entities {
		if definition.State != string(domain.StateDone) || uxFixtureEntityHidden(definition.ID, m.definitions) || fixtureHasActiveChildren(definition.ID, m.fixture.Entities) || !domain.Kind(definition.Kind).CanHaveDependencies() {
			continue
		}
		if err := m.service.Complete(ctx, m.ids[definition.ID]); err != nil {
			return fmt.Errorf("complete fixture entity %q: %w", definition.ID, err)
		}
	}
	return nil
}

func (m *uxFixtureMaterializer) setEntityDependencies(ctx context.Context) error {
	for _, definition := range m.fixture.Entities {
		if len(definition.DependsOn) == 0 {
			continue
		}
		dependencies := make([]domain.ID, 0, len(definition.DependsOn))
		for _, dependencyID := range definition.DependsOn {
			dependencies = append(dependencies, m.ids[dependencyID])
		}
		if err := m.service.SetDependencies(ctx, m.ids[definition.ID], dependencies); err != nil {
			return fmt.Errorf("set fixture dependencies for %q: %w", definition.ID, err)
		}
	}
	return nil
}

// verifyEntityStates checks that every entity with an explicit target state
// reached it after the state transitions.
func (m *uxFixtureMaterializer) verifyEntityStates() error {
	entities := m.service.Entities()
	for _, definition := range m.fixture.Entities {
		if definition.State == "" || (definition.State != string(domain.StateDeleted) && uxFixtureEntityHidden(definition.ID, m.definitions)) {
			continue
		}
		actual := domain.EntityState(entities, m.ids[definition.ID])
		if string(actual) != definition.State {
			return fmt.Errorf("fixture entity %q state = %s, want %s", definition.ID, actual, definition.State)
		}
	}
	return nil
}

// applyEntityTimestamps rewrites the stored timestamps of the entities that
// pin any, then reloads the service so the in-memory index matches storage.
func (m *uxFixtureMaterializer) applyEntityTimestamps() error {
	timestampsChanged := false
	for _, definition := range m.fixture.Entities {
		if definition.CreatedAt == nil && definition.UpdatedAt == nil && definition.CompletedAt == nil {
			continue
		}
		entity, err := m.service.Get(m.ids[definition.ID])
		if err != nil {
			return fmt.Errorf("load fixture entity %q timestamps: %w", definition.ID, err)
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
		if _, err := storage.WriteEntityAtomic(m.service.Root(), entity, nil); err != nil {
			return fmt.Errorf("write fixture entity %q timestamps: %w", definition.ID, err)
		}
		timestampsChanged = true
	}
	if timestampsChanged {
		if err := m.service.Reload(); err != nil {
			return fmt.Errorf("reload fixture timestamps: %w", err)
		}
	}
	return nil
}

func (m *uxFixtureMaterializer) createDocuments(ctx context.Context) error {
	for _, definition := range m.fixture.Documents {
		if _, err := m.service.CreateDocument(ctx, service.DocumentCreateInput{
			EntityID: m.ids[definition.EntityID], Title: definition.Title, Content: definition.Content,
		}); err != nil {
			return fmt.Errorf("create fixture document %q: %w", definition.ID, err)
		}
	}
	return nil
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
