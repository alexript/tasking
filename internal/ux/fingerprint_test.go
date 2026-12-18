package ux

import (
	"regexp"
	"strings"
	"testing"
)

func TestFingerprintFindingNormalizesStableContent(t *testing.T) {
	base := Finding{
		ID: "FND-1", Origin: FindingOriginAgent, RuleID: "focus_rule", Category: "usability",
		ScenarioID: "create-first-task", Screen: "entity-form", ControlID: "entity-form.priority",
		Expected: "Café\n is   usable", Actual: "Фокус\t не виден", Impact: "Ignored",
		Suggestion: "Ignored", EvidenceIDs: []string{"RPT-temporary/screen"}, Fingerprint: "old",
	}
	variants := []Finding{
		base,
		func() Finding {
			copy := base
			copy.ID = "FND-other"
			copy.Origin = FindingOriginRule
			copy.Severity = "high"
			copy.Impact = "Changed metadata"
			copy.Suggestion = "Changed suggestion"
			copy.EvidenceIDs = []string{"RPT-other/screens/final.json"}
			copy.Fingerprint = ""
			return copy
		}(),
		func() Finding {
			copy := base
			copy.Expected = "  Café is usable  "
			copy.Actual = " Фокус\nне   виден "
			return copy
		}(),
	}
	want := FingerprintFinding(base)
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(want) {
		t.Fatalf("fingerprint = %q", want)
	}
	for index, variant := range variants {
		if got := FingerprintFinding(variant); got != want {
			t.Errorf("variant %d fingerprint = %q, want %q", index, got, want)
		}
	}
}

func TestFingerprintFindingChangesWithProblemContent(t *testing.T) {
	base := Finding{Category: "usability", RuleID: "rule", ScenarioID: "scenario", Screen: "main", ControlID: "control", Expected: "expected", Actual: "actual"}
	tests := []struct {
		name   string
		mutate func(*Finding)
	}{
		{name: "category", mutate: func(f *Finding) { f.Category = "accessibility" }},
		{name: "rule", mutate: func(f *Finding) { f.RuleID = "other" }},
		{name: "scenario", mutate: func(f *Finding) { f.ScenarioID = "other" }},
		{name: "screen", mutate: func(f *Finding) { f.Screen = "other" }},
		{name: "control", mutate: func(f *Finding) { f.ControlID = "other" }},
		{name: "expected", mutate: func(f *Finding) { f.Expected = "other" }},
		{name: "actual", mutate: func(f *Finding) { f.Actual = "other" }},
	}
	want := FingerprintFinding(base)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			changed := base
			test.mutate(&changed)
			if got := FingerprintFinding(changed); got == want {
				t.Fatal("fingerprint did not change")
			}
		})
	}
}

func TestFingerprintMarkdownMarker(t *testing.T) {
	report := validReport()
	report.Findings[0].Fingerprint = FingerprintFinding(report.Findings[0])
	markdown := string(renderReportMarkdown(report))
	marker := "<!-- tasking-ux:fingerprint=" + report.Findings[0].Fingerprint + " -->"
	if !strings.Contains(markdown, marker) {
		t.Fatalf("report Markdown misses %q", marker)
	}
}

func TestFingerprintFindingNormalizesUnicode(t *testing.T) {
	composed := Finding{Category: "usability", ScenarioID: "scenario", Expected: "Café"}
	decomposed := composed
	decomposed.Expected = "Cafe\u0301"
	if FingerprintFinding(composed) != FingerprintFinding(decomposed) {
		t.Fatal("NFC-equivalent text produced different fingerprints")
	}
}
