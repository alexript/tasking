package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/domain"
)

var ErrNotInitialized = errors.New("tasking storage is not initialized")

type Issue struct {
	Code     string `json:"code" yaml:"code"`
	Path     string `json:"path,omitempty" yaml:"path,omitempty"`
	EntityID string `json:"entity_id,omitempty" yaml:"entity_id,omitempty"`
	Message  string `json:"message" yaml:"message"`
}

type Project struct {
	Root             string
	Entities         map[domain.ID]*domain.Entity
	Versions         map[domain.ID]Version
	Documents        map[domain.DocumentID]*domain.Document
	DocumentVersions map[domain.DocumentID]Version
	Plans            map[domain.RegressionPlanID]*domain.RegressionPlan
	PlanVersions     map[domain.RegressionPlanID]Version
	PlansByEntity    map[domain.ID][]domain.RegressionPlanID
	Runs             map[domain.RegressionRunID]*domain.RegressionRun
	RunVersions      map[domain.RegressionRunID]Version
	RunsByPlan       map[domain.RegressionPlanID][]domain.RegressionRunID
	Issues           []Issue
	Compatibility    *CompatibilityError
}

func (p *Project) Valid() bool {
	return len(p.Issues) == 0 && p.Compatibility == nil
}

func LoadProject(projectRoot string) (*Project, error) {
	return LoadProjectWithCapabilities(projectRoot, CurrentStorageCapabilities())
}

func LoadProjectWithCapabilities(projectRoot string, capabilities []string) (*Project, error) {
	root, directory, entries, err := openEntitiesDirectory(projectRoot)
	if err != nil {
		return nil, err
	}
	project := newProject(root)
	if err := project.loadEntityFiles(directory, entries, capabilities); err != nil {
		return nil, err
	}
	documentIssues, err := project.loadDocuments()
	if err != nil {
		return nil, err
	}
	project.Issues = append(project.Issues, documentIssues...)
	planIssues, err := project.loadRegressionPlans()
	if err != nil {
		return nil, err
	}
	project.Issues = append(project.Issues, planIssues...)
	runIssues, err := project.loadRegressionRuns()
	if err != nil {
		return nil, err
	}
	project.Issues = append(project.Issues, runIssues...)
	project.buildRegressionIndexes()
	project.validateLoadedEntities()
	sortProjectIssues(project.Issues)
	return project, nil
}

// openEntitiesDirectory resolves the project root and lists the entity
// files, reporting a not-initialized project when the directory is missing.
func openEntitiesDirectory(projectRoot string) (string, string, []os.DirEntry, error) {
	root, err := cleanDirectory(projectRoot)
	if err != nil {
		return "", "", nil, err
	}
	directory := filepath.Join(root, ProjectDirName, EntitiesDirName)
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return "", "", nil, fmt.Errorf("%w: %s", ErrNotInitialized, root)
	}
	if err != nil {
		return "", "", nil, fmt.Errorf("read entities: %w", err)
	}
	return root, directory, entries, nil
}

func newProject(root string) *Project {
	return &Project{
		Root: root, Entities: map[domain.ID]*domain.Entity{}, Versions: map[domain.ID]Version{},
		Documents: map[domain.DocumentID]*domain.Document{}, DocumentVersions: map[domain.DocumentID]Version{},
		Plans: map[domain.RegressionPlanID]*domain.RegressionPlan{}, PlanVersions: map[domain.RegressionPlanID]Version{},
		Runs: map[domain.RegressionRunID]*domain.RegressionRun{}, RunVersions: map[domain.RegressionRunID]Version{},
	}
}

// loadEntityFiles parses each entity file, recording parse, compatibility,
// filename, and duplicate-ID issues while filling the entity and version
// indexes.
func (p *Project) loadEntityFiles(directory string, entries []os.DirEntry, capabilities []string) error {
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		entity, err := ReadEntityFileWithCapabilities(path, capabilities)
		if err != nil {
			var compatibility *CompatibilityError
			if errors.As(err, &compatibility) {
				p.Compatibility = mergeCompatibility(p.Compatibility, compatibility)
			} else {
				p.Issues = append(p.Issues, Issue{Code: "parse", Path: path, Message: err.Error()})
			}
			continue
		}
		if expected := string(entity.ID) + ".md"; entry.Name() != expected {
			p.Issues = append(p.Issues, Issue{
				Code: "invalid_filename", Path: path, EntityID: string(entity.ID),
				Message: fmt.Sprintf("entity ID %s requires filename %s", entity.ID, expected),
			})
			continue
		}
		if _, exists := p.Entities[entity.ID]; exists {
			p.Issues = append(p.Issues, Issue{
				Code: "duplicate_id", Path: path, EntityID: string(entity.ID),
				Message: fmt.Sprintf("duplicate entity ID %s", entity.ID),
			})
			continue
		}
		version, err := FileVersion(path)
		if err != nil {
			return err
		}
		p.Entities[entity.ID] = entity
		p.Versions[entity.ID] = version
	}
	return nil
}

// validateLoadedEntities runs the cross-entity validation unless a
// compatibility error was already recorded.
func (p *Project) validateLoadedEntities() {
	if p.Compatibility == nil {
		p.Issues = append(p.Issues, ValidateEntities(p.Entities)...)
	}
}

// sortProjectIssues orders the issues by path, code, and message.
func sortProjectIssues(issues []Issue) {
	sort.Slice(issues, func(i, j int) bool {
		left, right := issues[i], issues[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Code != right.Code {
			return left.Code < right.Code
		}
		return left.Message < right.Message
	})
}

func ValidateEntities(entities map[domain.ID]*domain.Entity) []Issue {
	ids := sortedIDs(entities)
	var issues []Issue
	for _, id := range ids {
		entity := entities[id]
		if entity.ParentID != "" {
			parent := entities[entity.ParentID]
			if parent == nil {
				issues = append(issues, Issue{Code: "missing_parent", EntityID: string(id), Message: "parent " + string(entity.ParentID) + " does not exist"})
			} else if err := domain.ValidateParent(entity, parent); err != nil {
				issues = append(issues, Issue{Code: "invalid_parent", EntityID: string(id), Message: err.Error()})
			}
		}
		for _, dependencyID := range entity.DependsOn {
			dependency := entities[dependencyID]
			if dependency == nil {
				issues = append(issues, Issue{Code: "missing_dependency", EntityID: string(id), Message: "dependency " + string(dependencyID) + " does not exist"})
				continue
			}
			if !entity.Kind.CanHaveDependencies() || !dependency.Kind.CanHaveDependencies() {
				issues = append(issues, Issue{Code: "invalid_dependency", EntityID: string(id), Message: "dependency " + string(dependencyID) + " has an invalid type"})
			}
		}
		for _, relatedID := range entity.RelatedTo {
			related := entities[relatedID]
			if related == nil {
				issues = append(issues, Issue{Code: "missing_relation", EntityID: string(id), Message: "related entity " + string(relatedID) + " does not exist"})
				continue
			}
			if !entity.Kind.CanHaveRelations() || !related.Kind.CanHaveRelations() {
				issues = append(issues, Issue{Code: "invalid_relation", EntityID: string(id), Message: "related entity " + string(relatedID) + " has an invalid type"})
			}
		}
	}
	issues = append(issues, duplicateRelations(entities, ids)...)
	for _, cycle := range dependencyCycles(entities) {
		issues = append(issues, Issue{Code: "dependency_cycle", EntityID: cycle[0], Message: "dependency cycle: " + strings.Join(cycle, " -> ")})
	}
	return issues
}

func dependencyCycles(entities map[domain.ID]*domain.Entity) [][]string {
	state := map[domain.ID]uint8{}
	stack := []domain.ID{}
	seen := map[string]bool{}
	var cycles [][]string
	var visit func(domain.ID)
	visit = func(id domain.ID) {
		if state[id] == 2 {
			return
		}
		if state[id] == 1 {
			start := 0
			for start < len(stack) && stack[start] != id {
				start++
			}
			parts := make([]string, 0, len(stack)-start+1)
			for _, part := range stack[start:] {
				parts = append(parts, string(part))
			}
			parts = append(parts, string(id))
			key := strings.Join(parts, " -> ")
			if !seen[key] {
				seen[key] = true
				cycles = append(cycles, parts)
			}
			return
		}
		state[id] = 1
		stack = append(stack, id)
		for _, dependency := range entities[id].DependsOn {
			if entities[dependency] != nil {
				visit(dependency)
			}
		}
		stack = stack[:len(stack)-1]
		state[id] = 2
	}
	for _, id := range sortedIDs(entities) {
		visit(id)
	}
	return cycles
}

func duplicateRelations(entities map[domain.ID]*domain.Entity, ids []domain.ID) []Issue {
	seen := map[string]bool{}
	reported := map[string]bool{}
	var issues []Issue
	for _, id := range ids {
		entity := entities[id]
		for _, relatedID := range entity.RelatedTo {
			left, right := id, relatedID
			if right < left {
				left, right = right, left
			}
			key := string(left) + "->" + string(right)
			if seen[key] && !reported[key] {
				reported[key] = true
				issues = append(issues, Issue{
					Code: "duplicate_relation", EntityID: string(id),
					Message: "relation " + string(left) + " -> " + string(right) + " is stored more than once",
				})
			}
			seen[key] = true
		}
	}
	return issues
}

func sortedIDs(entities map[domain.ID]*domain.Entity) []domain.ID {
	ids := make([]domain.ID, 0, len(entities))
	for id := range entities {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
