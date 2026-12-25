package ux

import (
	"sort"
	"strings"
)

type RuleEngine struct{}

// dropDownIndicator is the Nerd Font chevron (same glyph as
// dropDownNerdFontIcon in the TUI) drawn next to dropdown fields.
const dropDownIndicator = '\U000F0043'

func NewRuleEngine() *RuleEngine { return &RuleEngine{} }

func (e *RuleEngine) Evaluate(report Report) []Finding {
	findings := []Finding{}
	seen := map[string]bool{}
	add := func(finding Finding, evidence []string) {
		finding.Origin = FindingOriginRule
		finding.RulesVersion = CurrentRulesVersion
		finding.ScenarioID = report.ScenarioID
		finding.Severity = "medium"
		finding.Category = "usability"
		finding.EvidenceIDs = append([]string(nil), evidence...)
		if len(finding.EvidenceIDs) == 0 && len(report.Evidence) > 0 {
			finding.EvidenceIDs = []string{report.Evidence[0].ID}
		}
		finding.Fingerprint = FingerprintFinding(finding)
		finding.ID = finding.RuleID + "-" + finding.Fingerprint[:12]
		if !seen[finding.Fingerprint] {
			seen[finding.Fingerprint] = true
			findings = append(findings, finding)
		}
	}
	for _, step := range report.Steps {
		if step.After != nil {
			for _, finding := range e.evaluateSnapshot(*step.After) {
				add(finding, step.EvidenceIDs)
			}
		}
		if step.Action.Key != nil && strings.EqualFold(step.Action.Key.Key, "Delete") && step.After != nil {
			confirmation := strings.ToLower(step.After.Text)
			if !strings.Contains(confirmation, "confirm") || !strings.Contains(confirmation, "delete") {
				add(newRuleFinding("destructive_action_without_clear_confirmation", step.After.Page, "", "Clear delete confirmation", "Confirmation is not visible", "A destructive action may be ambiguous"), step.EvidenceIDs)
			}
		}
	}
	if len(report.Steps) > 0 {
		tabOnly := true
		visited := map[string]bool{}
		var final *UXSnapshot
		for _, step := range report.Steps {
			if step.Action.Key == nil || !strings.EqualFold(step.Action.Key.Key, "Tab") {
				tabOnly = false
				break
			}
			if step.After != nil {
				visited[step.After.FocusControlID] = true
				final = step.After
			}
		}
		if tabOnly && final != nil {
			for _, control := range final.Controls {
				if control.Visible && control.Enabled && interactiveRole(control.Role) && !visited[control.ControlID] {
					add(newRuleFinding("interactive_control_unreachable", final.Page, control.ControlID, "Control is reachable by Tab", "Tab traversal never focused the control", "Keyboard users cannot reach the control"), report.EvidenceIDsForStep(len(report.Steps)))
				}
			}
		}
	}
	sort.Slice(findings, func(i, j int) bool { return findings[i].Fingerprint < findings[j].Fingerprint })
	return findings
}

func (r Report) EvidenceIDsForStep(number int) []string {
	ids := []string{}
	for _, evidence := range r.Evidence {
		if evidence.StepNumber == number {
			ids = append(ids, evidence.ID)
		}
	}
	sort.Strings(ids)
	return ids
}

func (e *RuleEngine) evaluateSnapshot(snapshot UXSnapshot) []Finding {
	findings := []Finding{}
	for _, control := range snapshot.Controls {
		if !control.Visible || !control.Enabled {
			continue
		}
		if interactiveInput(control.Role) && strings.TrimSpace(control.Label) == "" {
			findings = append(findings, newRuleFinding("input_without_label", snapshot.Page, control.ControlID, "Visible input label", "Input has no label", "The input purpose is unclear"))
		}
		if control.Role == "selector" && !selectorAffordanceVisible(control, snapshot) {
			findings = append(findings, newRuleFinding("selector_without_affordance", snapshot.Page, control.ControlID, "Visible dropdown indicator", "Selector has no dropdown indicator", "The control does not expose its interactive affordance"))
		}
		if control.Focused && !control.Style.Reverse && !control.Style.Bold && !control.Style.Underline {
			findings = append(findings, newRuleFinding("focus_without_visual_change", snapshot.Page, control.ControlID, "Visible focus style", "Focused control has no visual change", "Focus location is not perceivable"))
		}
	}
	if snapshot.Width < 100 && !strings.Contains(snapshot.Text, "?") {
		helpEnabled := false
		for _, binding := range snapshot.Bindings {
			if binding.ID == "help.open" && binding.Enabled {
				helpEnabled = true
			}
		}
		if !helpEnabled {
			findings = append(findings, newRuleFinding("help_unavailable_at_narrow_width", snapshot.Page, "", "Help remains discoverable at narrow width", "No help affordance is visible or active", "Users cannot discover available actions"))
		}
	}
	return findings
}

func newRuleFinding(ruleID, screen, controlID, expected, actual, impact string) Finding {
	return Finding{RuleID: ruleID, Screen: screen, ControlID: controlID, Expected: expected, Actual: actual, Impact: impact}
}

func interactiveInput(role string) bool {
	return role == "input" || role == "text" || role == "number" || role == "search" || role == "yaml"
}

// selectorAffordanceVisible reports whether the selector exposes a dropdown
// indicator, accepting both the plain ▼ glyph and the Nerd Font chevron. The
// indicator is drawn on screen next to the field and is not part of the
// captured label or value, so the control's rendered row is checked first.
func selectorAffordanceVisible(control ControlSnapshot, snapshot UXSnapshot) bool {
	if strings.ContainsRune(control.Label+control.Value, '▼') || strings.ContainsRune(control.Label+control.Value, dropDownIndicator) {
		return true
	}
	row := control.Bounds.Y
	lines := strings.Split(snapshot.Text, "\n")
	if row < 0 || row >= len(lines) {
		return false
	}
	return strings.ContainsRune(lines[row], '▼') || strings.ContainsRune(lines[row], dropDownIndicator)
}

func interactiveRole(role string) bool {
	return interactiveInput(role) || role == "selector" || role == "checkbox" || role == "button" || role == "tree" || role == "table"
}
