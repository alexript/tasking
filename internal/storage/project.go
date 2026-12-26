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
	root, err := cleanDirectory(projectRoot)
	if err != nil {
		return nil, err
	}
	directory := filepath.Join(root, ProjectDirName, EntitiesDirName)
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNotInitialized, root)
	}
	if err != nil {
		return nil, fmt.Errorf("read entities: %w", err)
	}
	project := &Project{
		Root: root, Entities: map[domain.ID]*domain.Entity{}, Versions: map[domain.ID]Version{},
		Documents: map[domain.DocumentID]*domain.Document{}, DocumentVersions: map[domain.DocumentID]Version{},
		Plans: map[domain.RegressionPlanID]*domain.RegressionPlan{}, PlanVersions: map[domain.RegressionPlanID]Version{},
		Runs: map[domain.RegressionRunID]*domain.RegressionRun{}, RunVersions: map[domain.RegressionRunID]Version{},
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		entity, err := ReadEntityFileWithCapabilities(path, capabilities)
		if err != nil {
			var compatibility *CompatibilityError
			if errors.As(err, &compatibility) {
				project.Compatibility = mergeCompatibility(project.Compatibility, compatibility)
			} else {
				project.Issues = append(project.Issues, Issue{Code: "parse", Path: path, Message: err.Error()})
			}
			continue
		}
		if expected := string(entity.ID) + ".md"; entry.Name() != expected {
			project.Issues = append(project.Issues, Issue{
				Code: "invalid_filename", Path: path, EntityID: string(entity.ID),
				Message: fmt.Sprintf("entity ID %s requires filename %s", entity.ID, expected),
			})
			continue
		}
		if _, exists := project.Entities[entity.ID]; exists {
			project.Issues = append(project.Issues, Issue{
				Code: "duplicate_id", Path: path, EntityID: string(entity.ID),
				Message: fmt.Sprintf("duplicate entity ID %s", entity.ID),
			})
			continue
		}
		version, err := FileVersion(path)
		if err != nil {
			return nil, err
		}
		project.Entities[entity.ID] = entity
		project.Versions[entity.ID] = version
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
	if project.Compatibility == nil {
		project.Issues = append(project.Issues, ValidateEntities(project.Entities)...)
	}
	sort.Slice(project.Issues, func(i, j int) bool {
		left, right := project.Issues[i], project.Issues[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Code != right.Code {
			return left.Code < right.Code
		}
		return left.Message < right.Message
	})
	return project, nil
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
