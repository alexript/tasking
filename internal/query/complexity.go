package query

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/domain"
)

const ComplexityAlgorithmVersion = "complexity-v1"

type ComplexityEvidence struct {
	Field string `json:"field"`
	Text  string `json:"text"`
}

type ComplexitySignal struct {
	Name         string               `json:"name"`
	Value        float64              `json:"value"`
	Weight       float64              `json:"weight"`
	Contribution float64              `json:"contribution"`
	Evidence     []ComplexityEvidence `json:"evidence"`
}

type ComplexityContext struct {
	TextRunes    int `json:"text_runes"`
	Words        int `json:"words"`
	Dependencies int `json:"dependencies"`
	Related      int `json:"related"`
	Children     int `json:"children"`
}

type ComplexityAssessment struct {
	AlgorithmVersion string             `json:"algorithm_version"`
	EntityID         domain.ID          `json:"entity_id"`
	Applicable       bool               `json:"applicable"`
	Score            float64            `json:"score"`
	Signals          []ComplexitySignal `json:"signals"`
	Context          ComplexityContext  `json:"context"`
	Reason           string             `json:"reason,omitempty"`
}

var complexityListItem = regexp.MustCompile(`(?m)^\s*(?:[-*+]|\d+[.)])\s+(.+?)\s*$`)
var complexityOutcomeSeparator = regexp.MustCompile(`(?i)\s*(?:;|\n|\s+and\s+|\s+а также\s+)\s*`)
var complexityComponent = regexp.MustCompile(`(?i)\b(tui|mcp|acp|cli|service|storage|query|config|domain)\b`)
var complexityFilePath = regexp.MustCompile(`[\w./-]+\.(?:go|md|yaml|yml|json)`)
var complexityAcceptance = regexp.MustCompile(`(?i)(acceptance|критери|провер|\btests?\b|\btesting\b|expected|готовност|done when|verify)`)

func TaskComplexity(index *Index, id domain.ID) (ComplexityAssessment, error) {
	if index == nil {
		return ComplexityAssessment{}, fmt.Errorf("entity index is required")
	}
	entity, ok := index.Entity(id)
	if !ok {
		return ComplexityAssessment{}, domain.WithEntityID(id, domain.ErrEntityNotFound)
	}
	return assessTaskComplexity(index.Snapshot(), entity), nil
}

func assessTaskComplexity(entities map[domain.ID]*domain.Entity, entity *domain.Entity) ComplexityAssessment {
	assessment := ComplexityAssessment{
		AlgorithmVersion: ComplexityAlgorithmVersion,
		EntityID:         entity.ID,
		Signals:          []ComplexitySignal{},
	}
	if entity.Kind != domain.KindTask {
		assessment.Reason = "complexity assessment applies only to tasks"
		return assessment
	}
	state := domain.EntityState(entities, entity.ID)
	if state == domain.StateDone || state == domain.StateDeleted {
		assessment.Reason = fmt.Sprintf("task state is %s", state)
		return assessment
	}
	assessment.Applicable = true
	fields := []ComplexityEvidence{{Field: "title", Text: entity.Title}, {Field: "description", Text: entity.Description}, {Field: "result", Text: entity.Result}}
	text := strings.Join([]string{entity.Title, entity.Description, entity.Result}, "\n")
	children := domain.ActiveChildren(entities, entity.ID)
	assessment.Context = ComplexityContext{
		TextRunes:    utf8.RuneCountInString(text),
		Words:        len(similarityTokens(text)),
		Dependencies: len(entity.DependsOn),
		Related:      len(entity.RelatedTo),
		Children:     len(children),
	}
	outcomes := complexityOutcomes(fields)
	if len(outcomes) >= 2 {
		assessment.addSignal("independent_results", cappedScore(int64(len(outcomes)), 3), 0.20, outcomes)
	}
	workItems := complexityWorkItems(fields)
	if len(workItems) >= 2 {
		assessment.addSignal("work_list", cappedScore(int64(len(workItems)), 4), 0.15, workItems)
	}
	components := complexityComponents(fields)
	if len(components) >= 2 {
		assessment.addSignal("multiple_components", cappedScore(int64(len(components)), 3), 0.15, components)
	}
	crossDependencies := complexityCrossDependencies(entities, entity)
	if len(crossDependencies) > 0 {
		assessment.addSignal("cross_dependencies", cappedScore(int64(len(crossDependencies)), 2), 0.15, crossDependencies)
	}
	if !complexityAcceptance.MatchString(text) && len(similarityTokens(entity.Description)) >= 3 {
		assessment.addSignal("unclear_acceptance", 1, 0.15, []ComplexityEvidence{{Field: "description", Text: complexitySnippet(entity.Description)}})
	}
	contextValue := complexityContextScore(assessment.Context)
	if contextValue > 0 {
		evidence := []ComplexityEvidence{{Field: "context", Text: fmt.Sprintf("%d runes, %d words, %d dependencies, %d related, %d children", assessment.Context.TextRunes, assessment.Context.Words, assessment.Context.Dependencies, assessment.Context.Related, assessment.Context.Children)}}
		assessment.addSignal("context_volume", contextValue, 0.20, evidence)
	}
	return assessment
}

const DefaultComplexTasksLimit = 10

type ComplexTasksOptions struct {
	Limit       int
	MinScore    float64
	AncestorID  domain.ID
	IncludeDone bool
}

type ComplexTaskCandidate struct {
	Entity     *domain.Entity
	State      domain.State
	Assessment ComplexityAssessment
	Children   []domain.ID
	BlockedBy  []domain.ID
}

// EffectiveComplexTasksOptions returns the options FindComplexTasks applies
// after filling unset fields and clamping values, so callers can report the
// applied defaults.
func EffectiveComplexTasksOptions(options ComplexTasksOptions) ComplexTasksOptions {
	limit := options.Limit
	if limit <= 0 {
		limit = DefaultComplexTasksLimit
	}
	minScore := options.MinScore
	if minScore < 0 {
		minScore = 0
	}
	if minScore > 1 {
		minScore = 1
	}
	return ComplexTasksOptions{Limit: limit, MinScore: minScore, AncestorID: options.AncestorID, IncludeDone: options.IncludeDone}
}

// FindComplexTasks ranks open tasks by their explainable complexity score for
// decomposition recommendations. Deleted tasks are always excluded; done
// tasks only when IncludeDone is false. Each candidate reports the computed
// state, the assessment with signals and context, the active subtask and bug
// children, and the unfinished dependencies.
func FindComplexTasks(index *Index, options ComplexTasksOptions) ([]ComplexTaskCandidate, error) {
	if index == nil {
		return nil, fmt.Errorf("entity index is required")
	}
	effective := EffectiveComplexTasksOptions(options)
	if effective.AncestorID != "" {
		if _, ok := index.Entity(effective.AncestorID); !ok {
			return []ComplexTaskCandidate{}, nil
		}
	}
	entities := index.Snapshot()
	candidates := []ComplexTaskCandidate{}
	for _, id := range index.KindIDs(domain.KindTask) {
		entity := entities[id]
		if entity == nil {
			continue
		}
		if entity.DeletedAt != nil {
			continue
		}
		state := domain.EntityState(entities, id)
		if state == domain.StateDeleted {
			continue
		}
		if state == domain.StateDone && !effective.IncludeDone {
			continue
		}
		if effective.AncestorID != "" && !indexIsDescendantOf(index, entity, effective.AncestorID) {
			continue
		}
		assessment := assessTaskComplexity(entities, entity)
		if assessment.Score < effective.MinScore {
			continue
		}
		children := domain.ActiveChildren(entities, id)
		childIDs := make([]domain.ID, 0, len(children))
		for _, child := range children {
			childIDs = append(childIDs, child.ID)
		}
		sort.Slice(childIDs, func(left, right int) bool { return childIDs[left] < childIDs[right] })
		candidates = append(candidates, ComplexTaskCandidate{
			Entity:     entity,
			State:      state,
			Assessment: assessment,
			Children:   childIDs,
			BlockedBy:  domain.BlockedDependencies(entities, id),
		})
	}
	sort.Slice(candidates, func(left, right int) bool {
		if candidates[left].Assessment.Score != candidates[right].Assessment.Score {
			return candidates[left].Assessment.Score > candidates[right].Assessment.Score
		}
		if candidates[left].Entity.Priority != candidates[right].Entity.Priority {
			return candidates[left].Entity.Priority < candidates[right].Entity.Priority
		}
		if !candidates[left].Entity.CreatedAt.Equal(candidates[right].Entity.CreatedAt) {
			return candidates[left].Entity.CreatedAt.Before(candidates[right].Entity.CreatedAt)
		}
		return candidates[left].Entity.ID < candidates[right].Entity.ID
	})
	if len(candidates) > effective.Limit {
		candidates = candidates[:effective.Limit]
	}
	return candidates, nil
}

func (a *ComplexityAssessment) addSignal(name string, value, weight float64, evidence []ComplexityEvidence) {
	a.Signals = append(a.Signals, ComplexitySignal{
		Name: name, Value: roundedScore(value), Weight: weight, Contribution: roundedScore(value * weight), Evidence: evidence,
	})
	a.Score = roundedScore(a.Score + value*weight)
}

func complexityOutcomes(fields []ComplexityEvidence) []ComplexityEvidence {
	listItems := complexityWorkItems(fields)
	if len(listItems) >= 2 {
		return listItems
	}
	var result []ComplexityEvidence
	for _, field := range fields {
		if field.Field == "title" || strings.TrimSpace(field.Text) == "" {
			continue
		}
		parts := complexityOutcomeSeparator.Split(field.Text, -1)
		if len(parts) < 2 {
			continue
		}
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if len(similarityTokens(part)) >= 2 {
				result = append(result, ComplexityEvidence{Field: field.Field, Text: complexitySnippet(part)})
			}
		}
	}
	return result
}

func complexityWorkItems(fields []ComplexityEvidence) []ComplexityEvidence {
	var result []ComplexityEvidence
	for _, field := range fields {
		matches := complexityListItem.FindAllStringSubmatch(field.Text, -1)
		for _, match := range matches {
			if len(match) == 2 && strings.TrimSpace(match[1]) != "" {
				result = append(result, ComplexityEvidence{Field: field.Field, Text: complexitySnippet(match[1])})
			}
		}
	}
	return result
}

func complexityComponents(fields []ComplexityEvidence) []ComplexityEvidence {
	seen := map[string]bool{}
	result := []ComplexityEvidence{}
	for _, field := range fields {
		matches := complexityComponent.FindAllString(field.Text, -1)
		matches = append(matches, complexityFilePath.FindAllString(field.Text, -1)...)
		for _, match := range matches {
			key := strings.ToLower(match)
			if seen[key] {
				continue
			}
			seen[key] = true
			result = append(result, ComplexityEvidence{Field: field.Field, Text: match})
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Text != result[j].Text {
			return result[i].Text < result[j].Text
		}
		return result[i].Field < result[j].Field
	})
	return result
}

func complexityCrossDependencies(entities map[domain.ID]*domain.Entity, entity *domain.Entity) []ComplexityEvidence {
	result := []ComplexityEvidence{}
	for _, dependencyID := range entity.DependsOn {
		dependency := entities[dependencyID]
		if dependency == nil || dependency.ParentID == entity.ParentID {
			continue
		}
		result = append(result, ComplexityEvidence{Field: "dependencies", Text: string(dependencyID)})
	}
	return result
}

func complexityContextScore(context ComplexityContext) float64 {
	if context.TextRunes < 200 && context.Words < 30 && context.Dependencies+context.Related+context.Children < 2 {
		return 0
	}
	values := []float64{
		cappedScore(int64(context.TextRunes), 1200),
		cappedScore(int64(context.Words), 180),
		cappedScore(int64(context.Dependencies+context.Related+context.Children), 6),
	}
	return values[0]*0.4 + values[1]*0.3 + values[2]*0.3
}

func complexitySnippet(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	const maximum = 180
	if utf8.RuneCountInString(text) <= maximum {
		return text
	}
	runes := []rune(text)
	return string(runes[:maximum-1]) + "…"
}
