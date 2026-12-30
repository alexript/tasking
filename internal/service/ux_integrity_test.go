package service

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/ux"
)

func uxIntegrityPersona(id string) []byte {
	return []byte("id: " + id + "\nversion: 1\nname: Newcomer\ndescription: First session\nexperience: none\ngoals:\n  - Create work\n")
}

func uxIntegrityScenario(id string, version, fixture int) []byte {
	return []byte("id: " + id + "\nversion: " + strconv.Itoa(version) + "\ntitle: Explore\ngoal: Explore the tree\nfixture:\n  version: " + strconv.Itoa(fixture) + "\n  entities:\n    - id: epic\n      kind: epic\n      title: Delivery\nsuccess_criteria:\n  - id: created\n    description: Epic is visible\n    control_id: main.entities\n    expected: Delivery\nmax_steps: 40\n")
}

func uxIntegrityReport(id, personaID, scenarioID string, scenarioVersion, fixtureVersion int, replayOf string) ux.Report {
	return ux.Report{
		ID: id, ReportVersion: ux.CurrentReportVersion, PersonaID: personaID, ScenarioID: scenarioID,
		ScenarioVersion: scenarioVersion, FixtureVersion: fixtureVersion, RulesVersion: ux.CurrentRulesVersion,
		StartedAt:  time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC),
		FinishedAt: time.Date(2026, 12, 20, 10, 5, 0, 0, time.UTC),
		Summary:    "Run", GoalAchieved: true, EndReason: "finished",
		Steps: []ux.Step{}, Findings: []ux.Finding{}, Evidence: []ux.Evidence{{ID: "action-log", Kind: "steps"}},
		Events: []ux.ServiceEvent{}, Criteria: []ux.CriterionResult{{CriterionID: "created", Achieved: true}},
		ReplayOfReportID: replayOf,
	}
}

func TestUXReferenceIssuesRenameLeavesReferences(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedUXReferencesProject(t, svc)
	if err := svc.CreateUXResource(t.Context(), ".tasking/ux/personas/veteran.yaml", uxIntegrityPersona("veteran")); err != nil {
		t.Fatal(err)
	}
	report := uxIntegrityReport("RPT-R", "veteran", "explore", ux.CurrentScenarioVersion, ux.CurrentFixtureVersion, "")
	if _, err := ux.NewStore(svc.Root()).Save(report); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "main", report.ID, false); err != nil {
		t.Fatal(err)
	}

	issues := svc.UXReferenceIssues(".tasking/ux/personas/veteran.yaml", uxIntegrityPersona("renamed"))
	if len(issues) != 1 || issues[0].Blocking() {
		t.Fatalf("rename issues = %+v", issues)
	}
	if issues[0].Blocking() {
		t.Fatal("rename issue must be a warning")
	}
	if !strings.Contains(issues[0].Message, `renaming persona "veteran" to "renamed"`) ||
		!strings.Contains(issues[0].Message, "baselines main") || !strings.Contains(issues[0].Message, "reports RPT-R") {
		t.Fatalf("rename issue message = %q", issues[0].Message)
	}

	if issues := svc.UXReferenceIssues(".tasking/ux/personas/veteran.yaml", uxIntegrityPersona("veteran")); len(issues) != 0 {
		t.Fatalf("same id must not warn: %+v", issues)
	}
	if issues := svc.UXReferenceIssues(".tasking/ux/personas/fresh.yaml", uxIntegrityPersona("fresh")); len(issues) != 0 {
		t.Fatalf("new resource must not warn: %+v", issues)
	}
}

func TestUXReferenceIssuesScenarioVersionMismatch(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedUXReferencesProject(t, svc)

	report := uxIntegrityReport("RPT-V", "newcomer", "explore", 2, 2, "")
	if _, err := ux.NewStore(svc.Root()).Save(report); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "pinned", report.ID, false); err != nil {
		t.Fatal(err)
	}

	issues := svc.UXReferenceIssues(".tasking/ux/scenarios/explore.yaml", uxIntegrityScenario("explore", 3, 2))
	if len(issues) != 1 || !strings.Contains(issues[0].Message, `leaves references pinned on version 2 incompatible`) {
		t.Fatalf("version issues = %+v", issues)
	}

	issues = svc.UXReferenceIssues(".tasking/ux/scenarios/explore.yaml", uxIntegrityScenario("explore", 2, 3))
	if len(issues) != 1 || !strings.Contains(issues[0].Message, "fixture version 3 leaves references pinned on fixture version 2") {
		t.Fatalf("fixture issues = %+v", issues)
	}

	issues = svc.UXReferenceIssues(".tasking/ux/scenarios/explore.yaml", uxIntegrityScenario("explore", 2, 2))
	if len(issues) != 0 {
		t.Fatalf("matching versions must not warn: %+v", issues)
	}
}

func TestUXArchiveIssuesWarnAboutInboundReferences(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedUXReferencesProject(t, svc)

	if issues := svc.UXArchiveIssues(".tasking/ux/scenarios/explore.yaml"); len(issues) != 0 {
		t.Fatalf("no references must not warn: %+v", issues)
	}
	report := uxIntegrityReport("RPT-A", "newcomer", "explore", ux.CurrentScenarioVersion, ux.CurrentFixtureVersion, "")
	if _, err := ux.NewStore(svc.Root()).Save(report); err != nil {
		t.Fatal(err)
	}

	issues := svc.UXArchiveIssues(".tasking/ux/scenarios/explore.yaml")
	if len(issues) != 1 || !strings.Contains(issues[0].Message, "reports RPT-A relying on the archived copy") {
		t.Fatalf("report-only archive issues = %+v", issues)
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "main", report.ID, false); err != nil {
		t.Fatal(err)
	}

	issues = svc.UXArchiveIssues(".tasking/ux/scenarios/explore.yaml")
	if len(issues) != 1 || issues[0].Blocking() {
		t.Fatalf("archive issues = %+v", issues)
	}
	if !strings.Contains(issues[0].Message, `archiving scenario "explore" leaves baselines main and reports RPT-A relying on the archived copy`) {
		t.Fatalf("archive issue message = %q", issues[0].Message)
	}
}
