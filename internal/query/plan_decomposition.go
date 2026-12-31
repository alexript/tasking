package query

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/domain"
)

const DecompositionPlannerVersion = "decomposition-planner-v1"

const (
	decompositionTitleRunes    = 80
	decompositionAmbiguousRune = 200
	decompositionAmbiguousWord = 30
)

type SubtaskDraft struct {
	Index            int
	Title            string
	Description      string
	Priority         int64
	DependsOnIndexes []int
}

type DecompositionPlan struct {
	AlgorithmVersion   string
	EntityID           domain.ID
	Fingerprint        string
	Drafts             []SubtaskDraft
	Signals            []ComplexitySignal
	ExistingChildren   []domain.ID
	Warnings           []string
	NeedsClarification bool
	Questions          []string
}

type DecompositionOptions struct {
	Refinement string
}

// PlanDecomposition derives ordered subtask drafts from the independent
// results named in the task or subtask description without inventing
// requirements. The plan never mutates storage; ambiguous prose returns a
// clarification request instead of a plan, and an optional agent refinement
// supplies the missing structure as newline- or semicolon-separated outcomes.
// Decomposing a subtask or bug plans sibling drafts for its parent task, so
// the source must be childless.
func PlanDecomposition(index *Index, id domain.ID, options DecompositionOptions) (DecompositionPlan, error) {
	if index == nil {
		return DecompositionPlan{}, fmt.Errorf("entity index is required")
	}
	entity, ok := index.Entity(id)
	if !ok {
		return DecompositionPlan{}, domain.WithEntityID(id, domain.ErrEntityNotFound)
	}
	plan := DecompositionPlan{
		AlgorithmVersion: DecompositionPlannerVersion,
		EntityID:         entity.ID,
		Drafts:           []SubtaskDraft{},
		Signals:          []ComplexitySignal{},
		ExistingChildren: []domain.ID{},
		Warnings:         []string{},
		Questions:        []string{},
	}
	if entity.Kind != domain.KindTask && entity.Kind != domain.KindSubtask && entity.Kind != domain.KindBug {
		return DecompositionPlan{}, fmt.Errorf("decomposition planning applies only to tasks, subtasks, and bugs, got kind %q", entity.Kind)
	}
	entities := index.Snapshot()
	state := domain.EntityState(entities, entity.ID)
	if state == domain.StateDone || state == domain.StateDeleted {
		return DecompositionPlan{}, fmt.Errorf("%s state is %s; decomposition planning applies to active tasks, subtasks, and bugs", entity.Kind, state)
	}
	if entity.Kind == domain.KindSubtask || entity.Kind == domain.KindBug {
		if children := domain.ActiveChildren(entities, entity.ID); len(children) > 0 {
			return DecompositionPlan{}, fmt.Errorf("%s %s has active children; decomposition applies to childless subtasks and bugs", entity.Kind, entity.ID)
		}
		if entity.Kind == domain.KindBug {
			plan.Warnings = append(plan.Warnings, fmt.Sprintf("decomposing a bug creates sibling fix bugs under the parent task %s and completes the source bug with a decomposition result listing the fix bug IDs", entity.ParentID))
		} else {
			plan.Warnings = append(plan.Warnings, fmt.Sprintf("decomposing a subtask creates sibling subtasks under the parent task %s and completes the source subtask with a decomposition result", entity.ParentID))
		}
	}
	assessment := assessTaskComplexity(entities, entity)
	plan.Signals = append(plan.Signals, assessment.Signals...)

	children := domain.ActiveChildren(entities, entity.ID)
	for _, child := range children {
		plan.ExistingChildren = append(plan.ExistingChildren, child.ID)
	}
	if len(plan.ExistingChildren) > 0 {
		plan.Warnings = append(plan.Warnings, fmt.Sprintf("%s already has %d active children; created subtasks may duplicate existing work", entity.Kind, len(plan.ExistingChildren)))
	}
	if hasNamedSignal(assessment, "unclear_acceptance") {
		plan.Warnings = append(plan.Warnings, "acceptance criteria are not identifiable; verify every draft manually")
	}

	items := decompositionItems(entity, options.Refinement)
	refined := strings.TrimSpace(options.Refinement) != ""
	switch {
	case len(items) >= 2:
		plan.Drafts = decompositionDrafts(entity, items)
	case len(items) == 1:
		plan.Drafts = decompositionDrafts(entity, items)
		plan.Warnings = append(plan.Warnings, "only one independent result was identified; decomposition may not add value")
		if !refined && decompositionTextIsSubstantial(entity.Description) {
			plan.Drafts = []SubtaskDraft{}
			plan.Warnings = plan.Warnings[:len(plan.Warnings)-1]
			plan.NeedsClarification = true
			plan.Questions = append(plan.Questions,
				"the description does not separate independent results; list each outcome as a separate line or semicolon-separated item")
		}
	case decompositionTextIsSubstantial(entity.Description) && !refined:
		plan.NeedsClarification = true
		plan.Questions = append(plan.Questions,
			"the description does not separate independent results; list each outcome as a separate line or semicolon-separated item")
	default:
		plan.Warnings = append(plan.Warnings, "description does not contain identifiable independent results")
	}
	plan.Fingerprint = decompositionFingerprint(plan, entity)
	return plan, nil
}

func decompositionItems(entity *domain.Entity, refinement string) []string {
	if items := splitRefinementItems(refinement); len(items) > 0 {
		return items
	}
	fields := []ComplexityEvidence{
		{Field: "description", Text: entity.Description},
		{Field: "result", Text: entity.Result},
	}
	outcomes := complexityOutcomes(fields)
	texts := make([]string, 0, len(outcomes))
	for _, outcome := range outcomes {
		texts = append(texts, outcome.Text)
	}
	return texts
}

// splitRefinementItems builds outcome items from agent refinement. When the
// caller supplies multiple newline-separated lines, newline is the explicit
// outcome delimiter and each line stays one item (internal semicolons never
// split a line). A single-line refinement may separate outcomes with
// semicolons, but segments after ";" that do not look like standalone outcomes
// (continuation conjunction/subordinator or no leading action verb/label)
// are merged back into the preceding item instead of fragment drafts.
func splitRefinementItems(refinement string) []string {
	if strings.TrimSpace(refinement) == "" {
		return nil
	}
	var lines []string
	for _, line := range strings.Split(refinement, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	if len(lines) != 1 {
		return lines
	}
	var items []string
	for _, part := range strings.Split(lines[0], ";") {
		segment := strings.TrimSpace(part)
		if segment == "" {
			continue
		}
		if len(items) == 0 || !isRefinementFragment(segment) {
			items = append(items, segment)
			continue
		}
		items[len(items)-1] += "; " + segment
	}
	return items
}

var refinementContinuationPrefixes = []string{
	"и ", "а ", "но ", "что ", "чтобы ", "потому что", "так как", "поэтому ", "при этом ",
	"вместо ", "для этого ", "после чего", "где ", "который ", "которая ", "которое ", "которые ",
	"and ", "but ", "so that ", "which ", "where ", "while ",
}

var refinementActionPrefixes = []string{
	"добав", "обнов", "исправ", "удал", "созда", "реализу", "перепиш", "замен", "провер", "напиш",
	"покр", "выдел", "раздел", "вынес", "исключ", "сдела", "сделай", "доработ", "допиш", "перенес",
	"устран", "восстанов", "огранич", "расшир", "упрост", "ускор", "оптимиз", "стабилиз", "изолир",
	"унифиц", "внедр", "документир", "зафикс", "сохрани", "сохранить", "обеспеч", "собер", "убер",
	"введи", "приведи", "использу", "опиш", "уточн", "поддержи", "перевед", "выполн", "закры",
}

var refinementEnglishVerbs = []string{
	"add", "update", "create", "remove", "delete", "fix", "implement", "refactor", "rewrite",
	"migrate", "split", "extract", "cover", "write", "test", "verify", "check", "ensure",
	"replace", "move", "rename", "document", "introduce", "build", "wire", "expose", "support",
	"keep", "avoid", "exclude", "optimize", "simplify", "unify", "separate", "isolate",
	"stabilize", "prevent", "guard", "validate", "handle", "complete", "extend", "improve",
	"clean", "align", "merge", "deduplicate", "decouple", "consolidate", "set", "use", "adopt",
	"switch", "integrate", "define", "clarify", "specify", "make",
}

func isRefinementFragment(segment string) bool {
	lower := strings.ToLower(strings.TrimSpace(segment))
	for _, bullet := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(lower, bullet) {
			lower = strings.TrimSpace(strings.TrimPrefix(lower, bullet))
		}
	}
	if lower == "" {
		return true
	}
	for _, prefix := range refinementContinuationPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	if colon := strings.IndexByte(lower, ':'); colon > 0 && colon < 40 {
		return false
	}
	fields := strings.Fields(lower)
	if len(fields) == 0 {
		return true
	}
	first := strings.Trim(fields[0], ".,()\"'`")
	for _, suffix := range []string{"ть", "ться"} {
		if first != "путь" && strings.HasSuffix(first, suffix) {
			return false
		}
	}
	for _, prefix := range refinementActionPrefixes {
		if strings.HasPrefix(first, prefix) {
			return false
		}
	}
	for _, verb := range refinementEnglishVerbs {
		if first == verb || first == verb+"ing" || (strings.HasSuffix(verb, "e") && first == strings.TrimSuffix(verb, "e")+"ing") {
			return false
		}
	}
	return true
}

func decompositionDrafts(entity *domain.Entity, items []string) []SubtaskDraft {
	drafts := make([]SubtaskDraft, 0, len(items))
	for index, item := range items {
		drafts = append(drafts, SubtaskDraft{
			Index:            index,
			Title:            decompositionTitle(item),
			Description:      item,
			Priority:         entity.Priority,
			DependsOnIndexes: []int{},
		})
	}
	return drafts
}

func decompositionTitle(item string) string {
	if semi := strings.Index(item, ";"); semi > 0 {
		item = item[:semi]
	}
	title := strings.Join(strings.Fields(item), " ")
	if utf8.RuneCountInString(title) <= decompositionTitleRunes {
		return title
	}
	runes := []rune(title)
	cut := runes[:decompositionTitleRunes-1]
	if space := strings.LastIndex(string(cut), " "); space > decompositionTitleRunes/2 {
		cut = []rune(string(cut)[:space])
	}
	return string(cut) + "…"
}

func decompositionTextIsSubstantial(description string) bool {
	if utf8.RuneCountInString(description) >= decompositionAmbiguousRune {
		return true
	}
	return len(similarityTokens(description)) >= decompositionAmbiguousWord
}

func decompositionFingerprint(plan DecompositionPlan, entity *domain.Entity) string {
	hash := sha256.New()
	writeFingerprintPart(hash, plan.AlgorithmVersion)
	writeFingerprintPart(hash, string(plan.EntityID))
	writeFingerprintPart(hash, entity.Title)
	writeFingerprintPart(hash, entity.Description)
	writeFingerprintPart(hash, entity.Result)
	for _, draft := range plan.Drafts {
		writeFingerprintPart(hash, strconv.Itoa(draft.Index))
		writeFingerprintPart(hash, draft.Title)
		writeFingerprintPart(hash, draft.Description)
		writeFingerprintPart(hash, strconv.FormatInt(draft.Priority, 10))
		writeFingerprintPart(hash, strconv.Itoa(len(draft.DependsOnIndexes)))
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func writeFingerprintPart(hash interface{ Write([]byte) (int, error) }, part string) {
	hash.Write([]byte(part))
	hash.Write([]byte{0})
}

func hasNamedSignal(assessment ComplexityAssessment, name string) bool {
	for _, signal := range assessment.Signals {
		if signal.Name == name {
			return true
		}
	}
	return false
}
