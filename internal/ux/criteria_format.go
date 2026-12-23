package ux

import (
	"fmt"
	"strconv"
	"strings"
)

// OptionalBool returns a pointer to the value so optional boolean matchers
// can distinguish unset from false.
func OptionalBool(value bool) *bool {
	return &value
}

// CopyCriteria returns a deep copy of the criteria so editors can keep an
// original snapshot separate from the working copy.
func CopyCriteria(criteria []SuccessCriteria) []SuccessCriteria {
	copied := make([]SuccessCriteria, len(criteria))
	for index, criterion := range criteria {
		copied[index] = criterion
		if criterion.Cursor != nil {
			value := *criterion.Cursor
			copied[index].Cursor = &value
		}
		if criterion.StateDirty != nil {
			value := *criterion.StateDirty
			copied[index].StateDirty = &value
		}
		if criterion.StateBusy != nil {
			value := *criterion.StateBusy
			copied[index].StateBusy = &value
		}
	}
	return copied
}

// CompareCriteria returns the compatibility reasons between two criteria
// lists: a criterion that was removed or whose description or expectations
// changed. Adding criteria stays compatible.
func CompareCriteria(old, next []SuccessCriteria) []string {
	return compareSuccessCriteria(old, next)
}

// FormatCriteriaLabel renders a criterion for a single-line list item: the id,
// the first description line, and the compact summary of its expectations.
func FormatCriteriaLabel(criterion SuccessCriteria) string {
	description := strings.SplitN(strings.ReplaceAll(criterion.Description, "\r\n", "\n"), "\n", 2)[0]
	label := criterion.ID + " · " + strings.TrimSpace(description)
	for _, part := range CriterionMatcherSummary(criterion) {
		label += " · " + part
	}
	return label
}

// CriterionMatcherSummary lists the observable expectations of a criterion in
// the order they are evaluated: control, text, page, focus, cursor, state,
// and status line.
func CriterionMatcherSummary(criterion SuccessCriteria) []string {
	var parts []string
	if criterion.ControlID != "" {
		parts = append(parts, "control "+criterion.ControlID)
	}
	if criterion.Expected != "" {
		parts = append(parts, "expected "+quoteSummary(criterion.Expected))
	}
	if criterion.Page != "" {
		parts = append(parts, "page "+criterion.Page)
	}
	if criterion.Focus != "" {
		parts = append(parts, "focus "+criterion.Focus)
	}
	if criterion.Cursor != nil {
		if *criterion.Cursor {
			parts = append(parts, "cursor visible")
		} else {
			parts = append(parts, "cursor hidden")
		}
	}
	if criterion.StateDirty != nil {
		if *criterion.StateDirty {
			parts = append(parts, "state dirty")
		} else {
			parts = append(parts, "state clean")
		}
	}
	if criterion.StateBusy != nil {
		if *criterion.StateBusy {
			parts = append(parts, "state busy")
		} else {
			parts = append(parts, "state idle")
		}
	}
	if criterion.StateSelected != "" {
		parts = append(parts, "selected "+criterion.StateSelected)
	}
	if criterion.StateMinEntities > 0 {
		parts = append(parts, "entities >= "+strconv.Itoa(criterion.StateMinEntities))
	}
	if criterion.StatusLevel != "" {
		parts = append(parts, "status "+criterion.StatusLevel)
	}
	if criterion.StatusText != "" {
		parts = append(parts, "status "+quoteSummary(criterion.StatusText))
	}
	return parts
}

// quoteSummary shortens a matcher value for a list label and quotes it.
func quoteSummary(value string) string {
	summary := strings.ReplaceAll(value, "\r\n", "\n")
	summary = strings.TrimSpace(summary)
	summary = strings.ReplaceAll(summary, "\n", " ")
	runes := []rune(summary)
	if len(runes) > 24 {
		summary = string(runes[:24]) + "…"
	}
	return fmt.Sprintf("%q", summary)
}
