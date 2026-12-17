package ux

import (
	"reflect"
	"testing"
)

func TestRuleEngineSnapshotRules(t *testing.T) {
	tests := []struct {
		name   string
		ruleID string
		mutate func(*UXSnapshot)
	}{
		{name: "input without label", ruleID: "input_without_label", mutate: func(s *UXSnapshot) {
			s.Controls = append(s.Controls, ControlSnapshot{ControlID: "input", Role: "input", Visible: true, Enabled: true})
		}},
		{name: "selector without affordance", ruleID: "selector_without_affordance", mutate: func(s *UXSnapshot) {
			s.Controls = append(s.Controls, ControlSnapshot{ControlID: "selector", Role: "selector", Label: "Kind", Value: "epic", Visible: true, Enabled: true})
		}},
		{name: "focus without visual change", ruleID: "focus_without_visual_change", mutate: func(s *UXSnapshot) {
			for i := range s.Controls {
				if s.Controls[i].Focused {
					s.Controls[i].Style = StyleSnapshot{Role: "focus"}
				}
			}
		}},
		{name: "help unavailable narrow", ruleID: "help_unavailable_at_narrow_width", mutate: func(s *UXSnapshot) {
			s.Width, s.Text = 80, "narrow"
			for i := range s.Bindings {
				s.Bindings[i].Enabled = false
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := validReport()
			snapshot := validSnapshot("main")
			tt.mutate(snapshot)
			report.Steps[0].After = snapshot
			findings := NewRuleEngine().Evaluate(report)
			assertRuleFinding(t, findings, tt.ruleID)
			first := NewRuleEngine().Evaluate(report)
			second := NewRuleEngine().Evaluate(report)
			if !reflect.DeepEqual(first, second) {
				t.Fatal("rule findings are not deterministic")
			}
		})
	}
}

func TestRuleEngineNegativeSnapshotCases(t *testing.T) {
	report := validReport()
	snapshot := validSnapshot("main")
	snapshot.Width = 80
	snapshot.Text = "help ?"
	snapshot.Controls = append(snapshot.Controls,
		ControlSnapshot{ControlID: "input", Role: "input", Label: "Title", Visible: true, Enabled: true},
		ControlSnapshot{ControlID: "selector", Role: "selector", Label: "Kind", Value: "epic ▼", Visible: true, Enabled: true},
	)
	report.Steps[0].After = snapshot
	findings := NewRuleEngine().Evaluate(report)
	if len(findings) != 0 {
		t.Fatalf("unexpected findings: %#v", findings)
	}
	snapshot.Controls[1].Style.Foreground = "different-theme"
	report.Steps[0].After = snapshot
	if findings := NewRuleEngine().Evaluate(report); len(findings) != 0 {
		t.Fatalf("theme change created findings: %#v", findings)
	}
}

func TestRuleEngineTabReachability(t *testing.T) {
	report := validReport()
	first := validSnapshot("main")
	second := validSnapshot("main")
	second.Controls = append(second.Controls,
		ControlSnapshot{ControlID: "reachable", Role: "input", Label: "Reachable", Visible: true, Enabled: true, Focused: true},
		ControlSnapshot{ControlID: "unreachable", Role: "button", Label: "Save", Visible: true, Enabled: true},
	)
	second.FocusControlID = "reachable"
	for i := range second.Controls {
		if second.Controls[i].ControlID == "main.entities" {
			second.Controls[i].Focused = false
			second.Controls[i].Style.Reverse = false
		}
	}
	report.Steps[0].Action = Action{Key: &KeyAction{Key: "Tab"}}
	report.Steps[0].After = first
	report.Steps = append(report.Steps, Step{Number: 2, Expectation: "Next control", Action: Action{Key: &KeyAction{Key: "Tab"}}, After: second})
	findings := NewRuleEngine().Evaluate(report)
	assertRuleFinding(t, findings, "interactive_control_unreachable")
	second.FocusControlID = "main.entities"
	second.Controls[1].Focused = true
	second.Controls[2].Focused = false
	second.Controls = second.Controls[:2]
	second.Controls[0].Enabled = false
	report.Steps[1].After = second
	for _, finding := range NewRuleEngine().Evaluate(report) {
		if finding.RuleID == "interactive_control_unreachable" {
			t.Fatalf("reachable control reported unreachable: %#v", finding)
		}
	}
}

func TestRuleEngineDestructiveConfirmation(t *testing.T) {
	report := validReport()
	report.Steps[0].Action = Action{Key: &KeyAction{Key: "Delete"}}
	report.Steps[0].After.Text = "Task"
	assertRuleFinding(t, NewRuleEngine().Evaluate(report), "destructive_action_without_clear_confirmation")
	report.Steps[0].After.Text = "Confirm delete"
	for _, finding := range NewRuleEngine().Evaluate(report) {
		if finding.RuleID == "destructive_action_without_clear_confirmation" {
			t.Fatal("clear confirmation reported missing")
		}
	}
}

func assertRuleFinding(t *testing.T, findings []Finding, ruleID string) {
	t.Helper()
	for _, finding := range findings {
		if finding.RuleID == ruleID {
			if finding.RulesVersion != CurrentRulesVersion || finding.Fingerprint == "" || len(finding.EvidenceIDs) == 0 {
				t.Fatalf("incomplete finding: %#v", finding)
			}
			return
		}
	}
	t.Fatalf("rule %q did not trigger: %#v", ruleID, findings)
}
