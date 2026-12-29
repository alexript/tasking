package ux

import (
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	CurrentPersonaVersion  = 1
	CurrentScenarioVersion = 1
	CurrentFixtureVersion  = 1
	CurrentRulesVersion    = 1
	CurrentReportVersion   = 1
)

const (
	OldestSupportedScenarioVersion = 1
	OldestSupportedFixtureVersion  = 1
)

const (
	FindingOriginAgent = "agent"
	FindingOriginRule  = "rule"
)

type Persona struct {
	ID          string   `json:"id" yaml:"id"`
	Version     int      `json:"version" yaml:"version"`
	Name        string   `json:"name" yaml:"name"`
	Description string   `json:"description,omitempty" yaml:"description,omitempty"`
	Experience  string   `json:"experience,omitempty" yaml:"experience,omitempty"`
	Goals       []string `json:"goals,omitempty" yaml:"goals,omitempty"`
}

func (p Persona) Validate() error {
	if err := requiredError("id", p.ID); err != nil {
		return err
	}
	if err := positiveError("version", p.Version); err != nil {
		return err
	}
	if err := exactVersionError(p.Version, CurrentPersonaVersion); err != nil {
		return err
	}
	if err := requiredError("name", p.Name); err != nil {
		return err
	}
	return nil
}

// PersonaSmokeIssues returns the blocking issues that prevent an isolated
// smoke run of the persona: an invalid or duplicate id, a non-positive or
// unsupported version, blank name, description, or experience, and no
// meaningful goal.
func PersonaSmokeIssues(persona Persona, idTaken bool) []ResourceIssue {
	var issues []ResourceIssue
	if strings.TrimSpace(persona.ID) == "" {
		issues = append(issues, ResourceIssue{Field: "id", Message: "id is required"})
	} else if !ValidResourceID(persona.ID) {
		issues = append(issues, ResourceIssue{Field: "id", Message: "id may contain lowercase letters, digits, dot, dash and underscore"})
	}
	if idTaken {
		issues = append(issues, ResourceIssue{Field: "id", Message: fmt.Sprintf("id %q is already used by another persona", persona.ID)})
	}
	if persona.Version <= 0 {
		issues = append(issues, ResourceIssue{Field: "version", Message: "version must be positive"})
	} else if persona.Version != CurrentPersonaVersion {
		issues = append(issues, ResourceIssue{Field: "version", Message: fmt.Sprintf("unsupported version %d", persona.Version)})
	}
	if strings.TrimSpace(persona.Name) == "" {
		issues = append(issues, ResourceIssue{Field: "name", Message: "name is required"})
	}
	if strings.TrimSpace(persona.Description) == "" {
		issues = append(issues, ResourceIssue{Field: "description", Message: "description is required for a research persona"})
	}
	if strings.TrimSpace(persona.Experience) == "" {
		issues = append(issues, ResourceIssue{Field: "experience", Message: "experience is required for a research persona"})
	}
	meaningful := false
	for _, goal := range persona.Goals {
		if strings.TrimSpace(goal) != "" {
			meaningful = true
			break
		}
	}
	if !meaningful {
		issues = append(issues, ResourceIssue{Field: "goals", Message: "at least one meaningful goal is required"})
	}
	return issues
}

type Scenario struct {
	ID              string            `json:"id" yaml:"id"`
	Version         int               `json:"version" yaml:"version"`
	Title           string            `json:"title,omitempty" yaml:"title,omitempty"`
	Goal            string            `json:"goal" yaml:"goal"`
	Locale          string            `json:"locale,omitempty" yaml:"locale,omitempty"`
	Fixture         Fixture           `json:"fixture" yaml:"fixture"`
	SuccessCriteria []SuccessCriteria `json:"success_criteria" yaml:"success_criteria"`
	MaxSteps        int               `json:"max_steps" yaml:"max_steps"`
}

func (s Scenario) Validate() error {
	if err := requiredError("id", s.ID); err != nil {
		return err
	}
	if err := positiveError("version", s.Version); err != nil {
		return err
	}
	if err := minimumVersionError(s.Version, OldestSupportedScenarioVersion); err != nil {
		return err
	}
	if err := requiredError("goal", s.Goal); err != nil {
		return err
	}
	if err := s.Fixture.Validate(); err != nil {
		return fmt.Errorf("fixture: %w", err)
	}
	if len(s.SuccessCriteria) == 0 {
		return fmt.Errorf("success_criteria must contain at least one criterion")
	}
	seen := make(map[string]struct{}, len(s.SuccessCriteria))
	for i, criterion := range s.SuccessCriteria {
		if err := criterion.Validate(); err != nil {
			return fmt.Errorf("success_criteria[%d]: %w", i, err)
		}
		if remember(seen, criterion.ID) {
			return fmt.Errorf("success_criteria[%d]: duplicate id %q", i, criterion.ID)
		}
	}
	if s.MaxSteps <= 0 || s.MaxSteps > 1000 {
		return fmt.Errorf("max_steps must be between 1 and 1000")
	}
	return nil
}

type SuccessCriteria struct {
	ID               string `json:"id" yaml:"id"`
	Description      string `json:"description" yaml:"description"`
	ControlID        string `json:"control_id,omitempty" yaml:"control_id,omitempty"`
	Expected         string `json:"expected,omitempty" yaml:"expected,omitempty"`
	Page             string `json:"page,omitempty" yaml:"page,omitempty"`
	Focus            string `json:"focus,omitempty" yaml:"focus,omitempty"`
	Cursor           *bool  `json:"cursor_visible,omitempty" yaml:"cursor_visible,omitempty"`
	StateDirty       *bool  `json:"state_dirty,omitempty" yaml:"state_dirty,omitempty"`
	StateBusy        *bool  `json:"state_busy,omitempty" yaml:"state_busy,omitempty"`
	StateSelected    string `json:"state_selected,omitempty" yaml:"state_selected,omitempty"`
	StateMinEntities int    `json:"state_min_entities,omitempty" yaml:"state_min_entities,omitempty"`
	StatusLevel      string `json:"status_level,omitempty" yaml:"status_level,omitempty"`
	StatusText       string `json:"status_contains,omitempty" yaml:"status_contains,omitempty"`
}

// Observable status levels of a snapshot status line.
const (
	StatusLevelInfo  = "info"
	StatusLevelError = "error"
)

func (c SuccessCriteria) Validate() error {
	if err := requiredError("id", c.ID); err != nil {
		return err
	}
	if err := requiredError("description", c.Description); err != nil {
		return err
	}
	for _, matcher := range []struct{ name, value string }{
		{"control_id", c.ControlID}, {"expected", c.Expected}, {"page", c.Page},
		{"focus", c.Focus}, {"state_selected", c.StateSelected},
		{"status_level", c.StatusLevel}, {"status_contains", c.StatusText},
	} {
		if err := blankMatcherError(matcher.name, matcher.value); err != nil {
			return err
		}
	}
	if c.StatusLevel != "" && c.StatusLevel != StatusLevelInfo && c.StatusLevel != StatusLevelError {
		return fmt.Errorf("status_level must be %q or %q", StatusLevelInfo, StatusLevelError)
	}
	if c.StateMinEntities < 0 {
		return fmt.Errorf("state_min_entities must be a positive count")
	}
	if !c.Observable() {
		return fmt.Errorf("expectation is required: declare control_id, expected, page, focus, cursor_visible, state_* or status_*")
	}
	return nil
}

// Observable reports whether the criterion declares at least one expectation
// that can fail against a snapshot; criteria without one are always vacuous.
func (c SuccessCriteria) Observable() bool {
	return strings.TrimSpace(c.ControlID) != "" || strings.TrimSpace(c.Expected) != "" ||
		strings.TrimSpace(c.Page) != "" || strings.TrimSpace(c.Focus) != "" ||
		c.Cursor != nil || c.StateDirty != nil || c.StateBusy != nil ||
		strings.TrimSpace(c.StateSelected) != "" || c.StateMinEntities > 0 ||
		strings.TrimSpace(c.StatusLevel) != "" || strings.TrimSpace(c.StatusText) != ""
}

type Fixture struct {
	Version       int                   `json:"version" yaml:"version"`
	Entities      []FixtureEntity       `json:"entities" yaml:"entities"`
	Documents     []FixtureDocument     `json:"documents,omitempty" yaml:"documents,omitempty"`
	Themes        []FixtureTheme        `json:"themes,omitempty" yaml:"themes,omitempty"`
	Configuration *FixtureConfiguration `json:"configuration,omitempty" yaml:"configuration,omitempty"`
}

type FixtureConfiguration struct {
	User    string `json:"user,omitempty" yaml:"user,omitempty"`
	Project string `json:"project,omitempty" yaml:"project,omitempty"`
}

type FixtureTheme struct {
	ID      string `json:"id" yaml:"id"`
	Content string `json:"content" yaml:"content"`
}

type FixtureDocument struct {
	ID       string `json:"id" yaml:"id"`
	Title    string `json:"title" yaml:"title"`
	EntityID string `json:"entity_id" yaml:"entity_id"`
	Content  string `json:"content,omitempty" yaml:"content,omitempty"`
}

func (f Fixture) Validate() error {
	if err := positiveError("version", f.Version); err != nil {
		return err
	}
	if err := minimumVersionError(f.Version, OldestSupportedFixtureVersion); err != nil {
		return err
	}
	indexes, err := f.validateEntities()
	if err != nil {
		return err
	}
	if err := f.validateHierarchy(indexes); err != nil {
		return err
	}
	if err := f.validateDependencyCycles(indexes); err != nil {
		return err
	}
	if err := f.validateStates(indexes); err != nil {
		return err
	}
	if err := f.validateDocuments(indexes); err != nil {
		return err
	}
	if err := f.validateThemes(); err != nil {
		return err
	}
	return validateFixtureConfiguration(f.Configuration)
}

// validateEntities validates each entity and indexes them by id, rejecting
// duplicate ids.
func (f Fixture) validateEntities() (map[string]int, error) {
	seen := make(map[string]struct{}, len(f.Entities))
	indexes := make(map[string]int, len(f.Entities))
	for i, entity := range f.Entities {
		if err := entity.Validate(); err != nil {
			return nil, fmt.Errorf("entities[%d]: %w", i, err)
		}
		if remember(seen, entity.ID) {
			return nil, fmt.Errorf("entities[%d]: duplicate id %q", i, entity.ID)
		}
		indexes[entity.ID] = i
	}
	return indexes, nil
}

// validateHierarchy checks parent existence and kind-to-parent rules and
// validates the dependency declarations of every entity.
func (f Fixture) validateHierarchy(indexes map[string]int) error {
	for i, entity := range f.Entities {
		if entity.ParentID != "" {
			if _, ok := indexes[entity.ParentID]; !ok {
				return fmt.Errorf("entities[%d].parent_id: unknown entity %q", i, entity.ParentID)
			}
		}
		expectedParent := map[string]string{
			"epic": "", "story": "epic", "task": "story", "subtask": "task", "bug": "task",
		}[entity.Kind]
		if entity.ParentID == "" {
			if expectedParent != "" {
				return fmt.Errorf("entities[%d].parent_id: %s requires parent %s", i, entity.Kind, expectedParent)
			}
		} else {
			if expectedParent == "" {
				return fmt.Errorf("entities[%d].parent_id: epic must not have a parent", i)
			}
			parent := f.Entities[indexes[entity.ParentID]]
			if parent.Kind != expectedParent {
				return fmt.Errorf("entities[%d].parent_id: %s requires parent %s, got %s", i, entity.Kind, expectedParent, parent.Kind)
			}
		}
		if len(entity.DependsOn) > 0 && entity.Kind != "task" && entity.Kind != "subtask" && entity.Kind != "bug" {
			return fmt.Errorf("entities[%d].depends_on: %s cannot have dependencies", i, entity.Kind)
		}
		for _, dependencyID := range entity.DependsOn {
			dependencyIndex, ok := indexes[dependencyID]
			if !ok {
				return fmt.Errorf("entities[%d].depends_on: unknown entity %q", i, dependencyID)
			}
			if dependencyID == entity.ID {
				return fmt.Errorf("entities[%d].depends_on: entity cannot depend on itself", i)
			}
			dependencyKind := f.Entities[dependencyIndex].Kind
			if dependencyKind != "task" && dependencyKind != "subtask" && dependencyKind != "bug" {
				return fmt.Errorf("entities[%d].depends_on: dependency %q has unsupported kind %s", i, dependencyID, dependencyKind)
			}
		}
	}
	return nil
}

func (f Fixture) validateDependencyCycles(indexes map[string]int) error {
	states := make(map[string]int, len(f.Entities))
	for i, entity := range f.Entities {
		if fixtureDependencyCycle(entity.ID, f.Entities, indexes, states) {
			return fmt.Errorf("entities[%d].depends_on: dependency cycle detected", i)
		}
	}
	return nil
}

// validateStates checks that the declared state of every visible entity
// matches the state derived from the hierarchy.
func (f Fixture) validateStates(indexes map[string]int) error {
	for i, entity := range f.Entities {
		if entity.State == "" || fixtureEntityHidden(entity.ID, f.Entities, indexes) {
			continue
		}
		derived := fixtureEntityState(entity.ID, f.Entities, indexes)
		if entity.State != derived {
			return fmt.Errorf("entities[%d].state: declared %s, derived %s", i, entity.State, derived)
		}
	}
	return nil
}

func (f Fixture) validateDocuments(indexes map[string]int) error {
	documentIDs := make(map[string]struct{}, len(f.Documents))
	for i, document := range f.Documents {
		if requiredString(document.ID) {
			return fmt.Errorf("documents[%d].id: id is required", i)
		}
		if remember(documentIDs, document.ID) {
			return fmt.Errorf("documents[%d].id: duplicate id %q", i, document.ID)
		}
		if requiredString(document.Title) {
			return fmt.Errorf("documents[%d].title: title is required", i)
		}
		if _, ok := indexes[document.EntityID]; !ok {
			return fmt.Errorf("documents[%d].entity_id: unknown entity %q", i, document.EntityID)
		}
	}
	return nil
}

func (f Fixture) validateThemes() error {
	themeIDs := make(map[string]struct{}, len(f.Themes))
	for i, theme := range f.Themes {
		if !safePathComponent(theme.ID) {
			return fmt.Errorf("themes[%d].id: invalid id %q", i, theme.ID)
		}
		if remember(themeIDs, theme.ID) {
			return fmt.Errorf("themes[%d].id: duplicate id %q", i, theme.ID)
		}
		if requiredString(theme.Content) {
			return fmt.Errorf("themes[%d].content: content is required", i)
		}
	}
	return nil
}

func validateFixtureConfiguration(configuration *FixtureConfiguration) error {
	if configuration == nil {
		return nil
	}
	for _, layer := range []struct {
		name    string
		content string
	}{{"user", configuration.User}, {"project", configuration.Project}} {
		if strings.TrimSpace(layer.content) == "" {
			continue
		}
		var values map[string]any
		if err := yaml.Unmarshal([]byte(layer.content), &values); err != nil || values == nil {
			return fmt.Errorf("configuration.%s: expected a YAML mapping", layer.name)
		}
	}
	return nil
}

func fixtureDependencyCycle(id string, entities []FixtureEntity, indexes map[string]int, states map[string]int) bool {
	if states[id] == 1 {
		return true
	}
	if states[id] == 2 {
		return false
	}
	states[id] = 1
	for _, dependencyID := range entities[indexes[id]].DependsOn {
		if fixtureDependencyCycle(dependencyID, entities, indexes, states) {
			return true
		}
	}
	states[id] = 2
	return false
}

func fixtureEntityHidden(id string, entities []FixtureEntity, indexes map[string]int) bool {
	entity := entities[indexes[id]]
	if entity.State == "deleted" {
		return true
	}
	return entity.ParentID != "" && fixtureEntityHidden(entity.ParentID, entities, indexes)
}

func fixtureEntityDone(id string, entities []FixtureEntity, indexes map[string]int) bool {
	entity := entities[indexes[id]]
	if entity.State == "deleted" {
		return true
	}
	activeChildren := fixtureActiveChildren(id, entities)
	if len(activeChildren) == 0 {
		return entity.Kind != "epic" && entity.Kind != "story" && entity.State == "done"
	}
	for _, childID := range activeChildren {
		if !fixtureEntityDone(childID, entities, indexes) {
			return false
		}
	}
	return true
}

func fixtureEntityState(id string, entities []FixtureEntity, indexes map[string]int) string {
	if fixtureEntityHidden(id, entities, indexes) {
		return "deleted"
	}
	if fixtureEntityDone(id, entities, indexes) {
		return "done"
	}
	entity := entities[indexes[id]]
	for _, dependencyID := range entity.DependsOn {
		dependency := entities[indexes[dependencyID]]
		if dependency.State != "deleted" && !fixtureEntityDone(dependencyID, entities, indexes) {
			return "blocked"
		}
	}
	if len(fixtureActiveChildren(id, entities)) > 0 {
		return "open"
	}
	return "ready"
}

func fixtureActiveChildren(id string, entities []FixtureEntity) []string {
	children := []string{}
	for _, candidate := range entities {
		if candidate.ParentID == id && candidate.State != "deleted" {
			children = append(children, candidate.ID)
		}
	}
	return children
}

type FixtureEntity struct {
	ID          string     `json:"id" yaml:"id"`
	Kind        string     `json:"kind" yaml:"kind"`
	Title       string     `json:"title" yaml:"title"`
	Description string     `json:"description,omitempty" yaml:"description,omitempty"`
	ParentID    string     `json:"parent_id,omitempty" yaml:"parent_id,omitempty"`
	Priority    int        `json:"priority,omitempty" yaml:"priority,omitempty"`
	State       string     `json:"state,omitempty" yaml:"state,omitempty"`
	DependsOn   []string   `json:"depends_on,omitempty" yaml:"depends_on,omitempty"`
	CreatedAt   *time.Time `json:"created_at,omitempty" yaml:"created_at,omitempty"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty" yaml:"updated_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty" yaml:"completed_at,omitempty"`
}

func (e FixtureEntity) Validate() error {
	if err := requiredError("id", e.ID); err != nil {
		return err
	}
	switch e.Kind {
	case "epic", "story", "task", "subtask", "bug":
	default:
		return fmt.Errorf("kind must be epic, story, task, subtask, or bug")
	}
	if err := requiredError("title", e.Title); err != nil {
		return err
	}
	if e.Priority < 0 {
		return fmt.Errorf("priority must not be negative")
	}
	switch e.State {
	case "", "open", "ready", "blocked", "done", "deleted":
	default:
		return fmt.Errorf("state must be open, ready, blocked, done, or deleted")
	}
	return nil
}

type Rectangle struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type StyleSnapshot struct {
	Role       string `json:"role,omitempty"`
	Foreground string `json:"foreground,omitempty"`
	Background string `json:"background,omitempty"`
	Bold       bool   `json:"bold,omitempty"`
	Underline  bool   `json:"underline,omitempty"`
	Reverse    bool   `json:"reverse,omitempty"`
}

type ControlSnapshot struct {
	ControlID string `json:"control_id"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	// Text carries the control's rendered content for container controls
	// such as trees, where Value holds only the current selection.
	Text    string        `json:"text,omitempty"`
	Role    string        `json:"role"`
	Bounds  Rectangle     `json:"bounds"`
	Enabled bool          `json:"enabled"`
	Visible bool          `json:"visible"`
	Focused bool          `json:"focused"`
	Style   StyleSnapshot `json:"style"`
}

func (c ControlSnapshot) Validate() error {
	if err := requiredError("control_id", c.ControlID); err != nil {
		return err
	}
	if c.Bounds.Width < 0 || c.Bounds.Height < 0 {
		return fmt.Errorf("bounds dimensions cannot be negative")
	}
	return nil
}

type StatusSnapshot struct {
	Text  string `json:"text"`
	Level string `json:"level,omitempty"`
}

type BindingSnapshot struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type CursorSnapshot struct {
	X       int  `json:"x"`
	Y       int  `json:"y"`
	Visible bool `json:"visible"`
}

type AppStateSnapshot struct {
	Mode             string `json:"mode,omitempty"`
	SelectedEntityID string `json:"selected_entity_id,omitempty"`
	EntityCount      int    `json:"entity_count"`
	Dirty            bool   `json:"dirty,omitempty"`
	Busy             bool   `json:"busy,omitempty"`
}

type UXSnapshot struct {
	Page           string            `json:"page"`
	Width          int               `json:"width"`
	Height         int               `json:"height"`
	Text           string            `json:"text"`
	Controls       []ControlSnapshot `json:"controls"`
	FocusControlID string            `json:"focus_control_id,omitempty"`
	Status         StatusSnapshot    `json:"status"`
	Bindings       []BindingSnapshot `json:"bindings"`
	Cursor         CursorSnapshot    `json:"cursor"`
	State          AppStateSnapshot  `json:"state"`
}

func (s UXSnapshot) Validate() error {
	if err := requiredError("page", s.Page); err != nil {
		return err
	}
	if s.Width <= 0 || s.Height <= 0 {
		return fmt.Errorf("width and height must be positive")
	}
	seen := make(map[string]struct{}, len(s.Controls))
	focusedID := ""
	for i, control := range s.Controls {
		if err := control.Validate(); err != nil {
			return fmt.Errorf("controls[%d]: %w", i, err)
		}
		if remember(seen, control.ControlID) {
			return fmt.Errorf("controls[%d]: duplicate control_id %q", i, control.ControlID)
		}
		if control.Focused {
			if focusedID != "" {
				return fmt.Errorf("controls[%d]: multiple focused controls", i)
			}
			focusedID = control.ControlID
		}
	}
	if s.FocusControlID != "" {
		if _, ok := seen[s.FocusControlID]; !ok {
			return fmt.Errorf("focus_control_id references unknown control %q", s.FocusControlID)
		}
	}
	if s.FocusControlID != focusedID {
		return fmt.Errorf("focus_control_id must match the focused control")
	}
	bindingIDs := make(map[string]struct{}, len(s.Bindings))
	for i, binding := range s.Bindings {
		if requiredString(binding.ID) {
			return fmt.Errorf("bindings[%d].id is required", i)
		}
		if remember(bindingIDs, binding.ID) {
			return fmt.Errorf("bindings[%d]: duplicate id %q", i, binding.ID)
		}
	}
	return nil
}

func (s UXSnapshot) Canonical() UXSnapshot {
	canonical := s
	canonical.Controls = append([]ControlSnapshot(nil), s.Controls...)
	sort.Slice(canonical.Controls, func(i, j int) bool {
		return canonical.Controls[i].ControlID < canonical.Controls[j].ControlID
	})
	canonical.Bindings = append([]BindingSnapshot(nil), s.Bindings...)
	sort.Slice(canonical.Bindings, func(i, j int) bool {
		left, right := canonical.Bindings[i], canonical.Bindings[j]
		if left.ID != right.ID {
			return left.ID < right.ID
		}
		if left.Key != right.Key {
			return left.Key < right.Key
		}
		if left.Description != right.Description {
			return left.Description < right.Description
		}
		return !left.Enabled && right.Enabled
	})
	return canonical
}

func (s UXSnapshot) MarshalJSON() ([]byte, error) {
	type snapshotJSON UXSnapshot
	return json.Marshal(snapshotJSON(s.Canonical()))
}

type KeyAction struct {
	Key       string   `json:"key"`
	Modifiers []string `json:"modifiers,omitempty"`
}

type TextAction struct {
	Text string `json:"text"`
}

type ClickAction struct {
	ControlID string `json:"control_id,omitempty"`
	X         int    `json:"x,omitempty"`
	Y         int    `json:"y,omitempty"`
	Button    string `json:"button,omitempty"`
}

type ResizeAction struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type StorageWriteAction struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type RestartAction struct{}

type Action struct {
	Key          *KeyAction          `json:"key,omitempty"`
	Text         *TextAction         `json:"text,omitempty"`
	Click        *ClickAction        `json:"click,omitempty"`
	Resize       *ResizeAction       `json:"resize,omitempty"`
	StorageWrite *StorageWriteAction `json:"storage_write,omitempty"`
	Restart      *RestartAction      `json:"restart,omitempty"`
}

func (a Action) Validate() error {
	count := 0
	if a.Key != nil {
		count++
		if err := requiredError("key.key", a.Key.Key); err != nil {
			return err
		}
	}
	if a.Text != nil {
		count++
		if a.Text.Text == "" {
			return fmt.Errorf("text.text is required")
		}
	}
	if a.Click != nil {
		count++
	}
	if a.Resize != nil {
		count++
		if a.Resize.Width <= 0 || a.Resize.Height <= 0 {
			return fmt.Errorf("resize width and height must be positive")
		}
	}
	if a.StorageWrite != nil {
		count++
		if err := validateStorageWriteAction(a.StorageWrite); err != nil {
			return err
		}
	}
	if a.Restart != nil {
		count++
	}
	if count != 1 {
		return fmt.Errorf("exactly one of key, text, click, resize, storage_write, or restart is required")
	}
	return nil
}

func validateStorageWriteAction(action *StorageWriteAction) error {
	value := action.Path
	const prefix = ".tasking/entities/"
	if value == "" || strings.ContainsRune(value, '\x00') || strings.Contains(value, "\\") || path.IsAbs(value) || path.Clean(value) != value {
		return fmt.Errorf("storage_write.path must be a clean relative entity path")
	}
	name := ""
	for _, directory := range []string{prefix, ".tasking/documents/"} {
		if strings.HasPrefix(value, directory) {
			name = strings.TrimPrefix(value, directory)
			break
		}
	}
	if name == "" || path.Base(name) != name || path.Ext(name) != ".md" {
		return fmt.Errorf("storage_write.path must identify one Markdown file in .tasking/entities or .tasking/documents")
	}
	return nil
}

func (a Action) Canonical() Action {
	canonical := a
	if a.Key != nil {
		key := *a.Key
		key.Modifiers = append([]string(nil), a.Key.Modifiers...)
		sort.Strings(key.Modifiers)
		canonical.Key = &key
	}
	return canonical
}

type Evidence struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Path        string `json:"path,omitempty"`
	StepNumber  int    `json:"step_number,omitempty"`
	Description string `json:"description,omitempty"`
	SHA256      string `json:"sha256,omitempty"`
}

func (e Evidence) Validate() error {
	if err := requiredError("id", e.ID); err != nil {
		return err
	}
	if err := requiredError("kind", e.Kind); err != nil {
		return err
	}
	if e.Path != "" {
		if strings.ContainsRune(e.Path, '\x00') || strings.Contains(e.Path, "\\") || path.IsAbs(e.Path) || path.Clean(e.Path) != e.Path || e.Path == ".." || strings.HasPrefix(e.Path, "../") {
			return fmt.Errorf("path must be a clean relative path without traversal")
		}
	}
	return nil
}

type StateChange struct {
	Path   string `json:"path"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
}

type ServiceEvent struct {
	Sequence  int       `json:"sequence"`
	Timestamp time.Time `json:"timestamp"`
	Operation string    `json:"operation"`
	EntityID  string    `json:"entity_id,omitempty"`
	Message   string    `json:"message,omitempty"`
	Success   bool      `json:"success"`
	Error     string    `json:"error,omitempty"`
}

type Step struct {
	Number       int            `json:"number"`
	Timestamp    time.Time      `json:"timestamp"`
	Expectation  string         `json:"expectation"`
	Action       Action         `json:"action"`
	Before       *UXSnapshot    `json:"before,omitempty"`
	After        *UXSnapshot    `json:"after"`
	StateChanges []StateChange  `json:"state_changes,omitempty"`
	EvidenceIDs  []string       `json:"evidence_ids,omitempty"`
	Events       []ServiceEvent `json:"events,omitempty"`
	LimitReached bool           `json:"limit_reached,omitempty"`
}

func (s Step) Validate() error {
	return s.validate(true)
}

func (s Step) validate(requireAfter bool) error {
	if err := positiveError("number", s.Number); err != nil {
		return err
	}
	if requiredString(s.Expectation) {
		return fmt.Errorf("expectation is required before action")
	}
	if err := s.Action.Validate(); err != nil {
		return fmt.Errorf("action: %w", err)
	}
	if requireAfter && s.After == nil {
		return fmt.Errorf("after snapshot is required")
	}
	if s.After != nil {
		if err := s.After.Validate(); err != nil {
			return fmt.Errorf("after: %w", err)
		}
	}
	if s.Before != nil {
		if err := s.Before.Validate(); err != nil {
			return fmt.Errorf("before: %w", err)
		}
	}
	changePaths := make(map[string]struct{}, len(s.StateChanges))
	for i, change := range s.StateChanges {
		if requiredString(change.Path) {
			return fmt.Errorf("state_changes[%d].path is required", i)
		}
		if remember(changePaths, change.Path) {
			return fmt.Errorf("state_changes[%d]: duplicate path %q", i, change.Path)
		}
	}
	if err := validateEvents(s.Events); err != nil {
		return fmt.Errorf("events: %w", err)
	}
	return nil
}

func (s Step) Canonical() Step {
	canonical := s
	canonical.Action = s.Action.Canonical()
	if s.Before != nil {
		before := s.Before.Canonical()
		canonical.Before = &before
	}
	if s.After != nil {
		after := s.After.Canonical()
		canonical.After = &after
	}
	canonical.StateChanges = append([]StateChange(nil), s.StateChanges...)
	sort.Slice(canonical.StateChanges, func(i, j int) bool {
		left, right := canonical.StateChanges[i], canonical.StateChanges[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Before != right.Before {
			return left.Before < right.Before
		}
		return left.After < right.After
	})
	canonical.EvidenceIDs = sortedStrings(s.EvidenceIDs)
	canonical.Events = append([]ServiceEvent(nil), s.Events...)
	sort.Slice(canonical.Events, func(i, j int) bool {
		return serviceEventLess(canonical.Events[i], canonical.Events[j])
	})
	return canonical
}

func (s Step) MarshalJSON() ([]byte, error) {
	type stepJSON Step
	return json.Marshal(stepJSON(s.Canonical()))
}

type Finding struct {
	ID           string   `json:"id"`
	Origin       string   `json:"origin"`
	RuleID       string   `json:"rule_id,omitempty"`
	RulesVersion int      `json:"rules_version,omitempty"`
	Category     string   `json:"category"`
	Severity     string   `json:"severity"`
	ScenarioID   string   `json:"scenario_id"`
	Screen       string   `json:"screen"`
	ControlID    string   `json:"control_id,omitempty"`
	Expected     string   `json:"expected"`
	Actual       string   `json:"actual"`
	Impact       string   `json:"impact"`
	Suggestion   string   `json:"suggestion,omitempty"`
	EvidenceIDs  []string `json:"evidence_ids"`
	Fingerprint  string   `json:"fingerprint,omitempty"`
}

func (f Finding) Validate() error {
	if err := requiredError("id", f.ID); err != nil {
		return err
	}
	if f.Origin != FindingOriginAgent && f.Origin != FindingOriginRule {
		return fmt.Errorf("origin must be %q or %q", FindingOriginAgent, FindingOriginRule)
	}
	if f.Origin == FindingOriginRule {
		if requiredString(f.RuleID) {
			return fmt.Errorf("rule_id is required for rule findings")
		}
		if f.RulesVersion <= 0 {
			return fmt.Errorf("rules_version must be positive for rule findings")
		}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{name: "category", value: f.Category},
		{name: "severity", value: f.Severity},
		{name: "scenario_id", value: f.ScenarioID},
		{name: "screen", value: f.Screen},
		{name: "expected", value: f.Expected},
		{name: "actual", value: f.Actual},
		{name: "impact", value: f.Impact},
	} {
		if err := requiredError(field.name, field.value); err != nil {
			return err
		}
	}
	if len(f.EvidenceIDs) == 0 {
		return fmt.Errorf("evidence_ids must contain at least one reference")
	}
	return nil
}

func (f Finding) Canonical() Finding {
	canonical := f
	canonical.EvidenceIDs = sortedStrings(f.EvidenceIDs)
	return canonical
}

func (f Finding) MarshalJSON() ([]byte, error) {
	type findingJSON Finding
	return json.Marshal(findingJSON(f.Canonical()))
}

type CriterionResult struct {
	CriterionID string   `json:"criterion_id"`
	Achieved    bool     `json:"achieved"`
	Actual      string   `json:"actual,omitempty"`
	EvidenceIDs []string `json:"evidence_ids,omitempty"`
}

func (c CriterionResult) Validate() error {
	return requiredError("criterion_id", c.CriterionID)
}

type Report struct {
	ID               string            `json:"id"`
	ReportVersion    int               `json:"report_version"`
	PersonaID        string            `json:"persona_id"`
	ScenarioID       string            `json:"scenario_id"`
	ScenarioVersion  int               `json:"scenario_version"`
	FixtureVersion   int               `json:"fixture_version"`
	RulesVersion     int               `json:"rules_version"`
	Locale           string            `json:"locale,omitempty"`
	StartedAt        time.Time         `json:"started_at"`
	FinishedAt       time.Time         `json:"finished_at"`
	Summary          string            `json:"summary"`
	GoalAchieved     bool              `json:"goal_achieved"`
	EndReason        string            `json:"end_reason"`
	InitialSnapshot  *UXSnapshot       `json:"initial_snapshot,omitempty"`
	FinalSnapshot    *UXSnapshot       `json:"final_snapshot,omitempty"`
	Steps            []Step            `json:"steps"`
	Findings         []Finding         `json:"findings"`
	Evidence         []Evidence        `json:"evidence"`
	Events           []ServiceEvent    `json:"events,omitempty"`
	Criteria         []CriterionResult `json:"criteria"`
	ReplayOfReportID string            `json:"replay_of_report_id,omitempty"`
}

func (r Report) Validate() error {
	return r.validate(true)
}

// ValidateForReplay checks a stored report that serves as a replay source.
// Baselines saved without copied snapshots intentionally omit the per-step
// post-action snapshots, which a replay re-creates live, so their absence is
// not an error here; any snapshot that is present is still fully validated.
func (r Report) ValidateForReplay() error {
	return r.validate(false)
}

func (r Report) validate(requireStepSnapshots bool) error {
	if err := r.validateIdentifiers(); err != nil {
		return err
	}
	if err := r.validateVersions(); err != nil {
		return err
	}
	if err := r.validateRequiredFields(); err != nil {
		return err
	}
	if err := r.validateTimestamps(); err != nil {
		return err
	}
	evidenceIDs, err := r.validateEvidence()
	if err != nil {
		return err
	}
	if err := r.validateSteps(evidenceIDs, requireStepSnapshots); err != nil {
		return err
	}
	if err := r.validateFindings(evidenceIDs); err != nil {
		return err
	}
	if err := r.validateCriteria(evidenceIDs); err != nil {
		return err
	}
	if err := validateEvents(r.Events); err != nil {
		return fmt.Errorf("events: %w", err)
	}
	if r.InitialSnapshot != nil {
		if err := r.InitialSnapshot.Validate(); err != nil {
			return fmt.Errorf("initial_snapshot: %w", err)
		}
	}
	if r.FinalSnapshot != nil {
		if err := r.FinalSnapshot.Validate(); err != nil {
			return fmt.Errorf("final_snapshot: %w", err)
		}
	}
	return nil
}

// validateIdentifiers checks the report id and its path safety.
func (r Report) validateIdentifiers() error {
	if err := requiredError("id", r.ID); err != nil {
		return err
	}
	if !safePathComponent(r.ID) {
		return fmt.Errorf("id must be a safe single path component")
	}
	return nil
}

// validateVersions checks the report and rules versions against the supported
// ones and requires positive scenario and fixture versions.
func (r Report) validateVersions() error {
	for _, field := range []struct {
		name      string
		value     int
		supported int
	}{
		{name: "report_version", value: r.ReportVersion, supported: CurrentReportVersion},
		{name: "rules_version", value: r.RulesVersion, supported: CurrentRulesVersion},
	} {
		if err := positiveError(field.name, field.value); err != nil {
			return err
		}
		if err := supportedFieldVersionError(field.name, field.value, field.supported); err != nil {
			return err
		}
	}
	for _, field := range []struct {
		name  string
		value int
	}{
		{name: "scenario_version", value: r.ScenarioVersion},
		{name: "fixture_version", value: r.FixtureVersion},
	} {
		if err := positiveError(field.name, field.value); err != nil {
			return err
		}
	}
	return nil
}

func (r Report) validateRequiredFields() error {
	for _, field := range []struct {
		name  string
		value string
	}{
		{name: "persona_id", value: r.PersonaID},
		{name: "scenario_id", value: r.ScenarioID},
		{name: "end_reason", value: r.EndReason},
	} {
		if err := requiredError(field.name, field.value); err != nil {
			return err
		}
	}
	return nil
}

func (r Report) validateTimestamps() error {
	if r.StartedAt.IsZero() {
		return fmt.Errorf("started_at is required")
	}
	if r.FinishedAt.IsZero() {
		return fmt.Errorf("finished_at is required")
	}
	if r.FinishedAt.Before(r.StartedAt) {
		return fmt.Errorf("finished_at cannot precede started_at")
	}
	return nil
}

// validateEvidence validates the evidence records and returns their ids for
// the reference checks of steps, findings, and criteria.
func (r Report) validateEvidence() (map[string]struct{}, error) {
	evidenceIDs := make(map[string]struct{}, len(r.Evidence))
	for i, evidence := range r.Evidence {
		if err := evidence.Validate(); err != nil {
			return nil, fmt.Errorf("evidence[%d]: %w", i, err)
		}
		if remember(evidenceIDs, evidence.ID) {
			return nil, fmt.Errorf("evidence[%d]: duplicate id %q", i, evidence.ID)
		}
	}
	return evidenceIDs, nil
}

func (r Report) validateSteps(evidenceIDs map[string]struct{}, requireSnapshots bool) error {
	for i, step := range r.Steps {
		if err := step.validate(requireSnapshots); err != nil {
			return fmt.Errorf("steps[%d]: %w", i, err)
		}
		if step.Number != i+1 {
			return fmt.Errorf("steps[%d].number must be %d", i, i+1)
		}
		if err := validateEvidenceRefs(step.EvidenceIDs, evidenceIDs); err != nil {
			return fmt.Errorf("steps[%d].evidence_ids: %w", i, err)
		}
	}
	return nil
}

func (r Report) validateFindings(evidenceIDs map[string]struct{}) error {
	findingIDs := make(map[string]struct{}, len(r.Findings))
	for i, finding := range r.Findings {
		if err := finding.Validate(); err != nil {
			return fmt.Errorf("findings[%d]: %w", i, err)
		}
		if remember(findingIDs, finding.ID) {
			return fmt.Errorf("findings[%d]: duplicate id %q", i, finding.ID)
		}
		if err := validateEvidenceRefs(finding.EvidenceIDs, evidenceIDs); err != nil {
			return fmt.Errorf("findings[%d].evidence_ids: %w", i, err)
		}
	}
	return nil
}

func (r Report) validateCriteria(evidenceIDs map[string]struct{}) error {
	criterionIDs := make(map[string]struct{}, len(r.Criteria))
	for i, criterion := range r.Criteria {
		if err := criterion.Validate(); err != nil {
			return fmt.Errorf("criteria[%d]: %w", i, err)
		}
		if remember(criterionIDs, criterion.CriterionID) {
			return fmt.Errorf("criteria[%d]: duplicate criterion_id %q", i, criterion.CriterionID)
		}
		if err := validateEvidenceRefs(criterion.EvidenceIDs, evidenceIDs); err != nil {
			return fmt.Errorf("criteria[%d].evidence_ids: %w", i, err)
		}
	}
	return nil
}

func validateEvidenceRefs(refs []string, known map[string]struct{}) error {
	for _, id := range refs {
		if _, ok := known[id]; !ok {
			return fmt.Errorf("unknown evidence %q", id)
		}
	}
	return nil
}

func validateEvents(events []ServiceEvent) error {
	sequences := make(map[int]struct{}, len(events))
	for i, event := range events {
		if event.Sequence <= 0 {
			return fmt.Errorf("[%d].sequence must be positive", i)
		}
		if remember(sequences, event.Sequence) {
			return fmt.Errorf("[%d]: duplicate sequence %d", i, event.Sequence)
		}
		if requiredString(event.Operation) {
			return fmt.Errorf("[%d].operation is required", i)
		}
	}
	return nil
}

func safePathComponent(value string) bool {
	if value == "" || value == "." || value == ".." || path.Base(value) != value || strings.HasSuffix(value, ".") {
		return false
	}
	for _, character := range value {
		if (character < 'a' || character > 'z') && (character < 'A' || character > 'Z') && (character < '0' || character > '9') && character != '-' && character != '_' && character != '.' {
			return false
		}
	}
	base := strings.ToUpper(strings.Split(value, ".")[0])
	if base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" {
		return false
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9' {
		return false
	}
	return true
}

func serviceEventLess(left, right ServiceEvent) bool {
	if left.Sequence != right.Sequence {
		return left.Sequence < right.Sequence
	}
	if !left.Timestamp.Equal(right.Timestamp) {
		return left.Timestamp.Before(right.Timestamp)
	}
	if left.Operation != right.Operation {
		return left.Operation < right.Operation
	}
	if left.EntityID != right.EntityID {
		return left.EntityID < right.EntityID
	}
	if left.Message != right.Message {
		return left.Message < right.Message
	}
	if left.Error != right.Error {
		return left.Error < right.Error
	}
	return !left.Success && right.Success
}

func (r Report) Canonical() Report {
	canonical := r
	if r.InitialSnapshot != nil {
		initial := r.InitialSnapshot.Canonical()
		canonical.InitialSnapshot = &initial
	}
	if r.FinalSnapshot != nil {
		final := r.FinalSnapshot.Canonical()
		canonical.FinalSnapshot = &final
	}
	canonical.Steps = append([]Step(nil), r.Steps...)
	for i := range canonical.Steps {
		canonical.Steps[i] = canonical.Steps[i].Canonical()
	}
	sort.Slice(canonical.Steps, func(i, j int) bool {
		return canonical.Steps[i].Number < canonical.Steps[j].Number
	})
	canonical.Findings = append([]Finding(nil), r.Findings...)
	for i := range canonical.Findings {
		canonical.Findings[i] = canonical.Findings[i].Canonical()
	}
	sort.Slice(canonical.Findings, func(i, j int) bool {
		return canonical.Findings[i].ID < canonical.Findings[j].ID
	})
	canonical.Evidence = append([]Evidence(nil), r.Evidence...)
	sort.Slice(canonical.Evidence, func(i, j int) bool {
		return canonical.Evidence[i].ID < canonical.Evidence[j].ID
	})
	canonical.Events = append([]ServiceEvent(nil), r.Events...)
	sort.Slice(canonical.Events, func(i, j int) bool {
		return serviceEventLess(canonical.Events[i], canonical.Events[j])
	})
	canonical.Criteria = append([]CriterionResult(nil), r.Criteria...)
	for i := range canonical.Criteria {
		canonical.Criteria[i].EvidenceIDs = sortedStrings(canonical.Criteria[i].EvidenceIDs)
	}
	sort.Slice(canonical.Criteria, func(i, j int) bool {
		left, right := canonical.Criteria[i], canonical.Criteria[j]
		if left.CriterionID != right.CriterionID {
			return left.CriterionID < right.CriterionID
		}
		if left.Actual != right.Actual {
			return left.Actual < right.Actual
		}
		return !left.Achieved && right.Achieved
	})
	return canonical
}

func (r Report) MarshalJSON() ([]byte, error) {
	type reportJSON Report
	return json.Marshal(reportJSON(r.Canonical()))
}

func sortedStrings(values []string) []string {
	result := append([]string(nil), values...)
	sort.Strings(result)
	return result
}
