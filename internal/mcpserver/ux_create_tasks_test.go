package mcpserver_test

import (
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

func TestUXCreateTasksDryRunDedupAndConflicts(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	entityService, _ := service.Open(root)
	epic, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Epic"})
	story, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindStory, Title: "Story", ParentID: epic.ID})
	parent, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Work parent", ParentID: story.ID})
	duplicateParent, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Duplicate parent", ParentID: story.ID})
	done, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindBug, Title: "Done duplicate", ParentID: duplicateParent.ID, Description: "<!-- tasking-ux:fingerprint=fp-done -->"})
	deleted, _ := entityService.Create(t.Context(), service.CreateInput{Kind: domain.KindBug, Title: "Deleted duplicate", ParentID: duplicateParent.ID, Description: "<!-- tasking-ux:fingerprint=fp-deleted -->"})
	result := "Fixed"
	if err := entityService.CompleteWithResult(t.Context(), done.ID, &result); err != nil {
		t.Fatal(err)
	}
	if err := entityService.Delete(t.Context(), deleted.ID); err != nil {
		t.Fatal(err)
	}
	report := uxCreateReport("RPT-CREATE", []ux.Finding{
		uxFinding("FND-high", "high", "fp-high"),
		uxFinding("FND-low", "low", "fp-low"),
		uxFinding("FND-done", "high", "fp-done"),
		uxFinding("FND-deleted", "critical", "fp-deleted"),
	})
	if _, err := ux.NewStore(root).Save(report); err != nil {
		t.Fatal(err)
	}
	session := connectTestServer(t, root)
	defer session.Close()
	before := entityService.Entities()

	var dry mcpserver.UXCreateTasksOutput
	callTestTool(t, session, "tasking_ux_create_tasks", map[string]any{
		"report_id": report.ID, "parent_id": parent.ID, "min_severity": "medium", "priority": 7,
	}, &dry)
	if !dry.DryRun || len(dry.Planned) != 1 || dry.Planned[0].Fingerprint != "fp-high" || dry.Planned[0].Priority != 7 || len(dry.Skipped) != 1 || len(dry.Conflicts) != 2 {
		t.Fatalf("dry run = %#v", dry)
	}
	description := dry.Planned[0].Description
	for _, wanted := range []string{"## User scenario", "## Steps to reproduce", "## Expected", "## Actual", "## Impact", "## Evidence", "RPT-CREATE", "steps.jsonl", "<!-- tasking-ux:fingerprint=fp-high -->"} {
		if !strings.Contains(description, wanted) {
			t.Errorf("draft misses %q:\n%s", wanted, description)
		}
	}
	if strings.Contains(description, root) || len(entityService.Entities()) != len(before) {
		t.Fatal("dry run changed storage or leaked a temporary path")
	}

	var created mcpserver.UXCreateTasksOutput
	callTestTool(t, session, "tasking_ux_create_tasks", map[string]any{
		"report_id": report.ID, "parent_id": parent.ID, "min_severity": "medium", "dry_run": false,
	}, &created)
	if created.DryRun || len(created.Created) != 1 || len(created.Duplicates) != 0 || len(created.Conflicts) != 2 {
		t.Fatalf("created = %#v", created)
	}
	entity := created.Created[0]
	if entity.Kind != domain.KindBug || entity.ParentID != parent.ID || entity.Priority != 20 {
		t.Fatalf("created entity = %#v", entity)
	}
	stored, err := storage.ReadEntityFile(storage.EntityPath(root, entity.ID))
	if err != nil || stored.Description != description || !strings.Contains(stored.Description, "tasking-ux:fingerprint=fp-high") {
		t.Fatalf("stored entity = %#v, %v", stored, err)
	}
	var repeated mcpserver.UXCreateTasksOutput
	callTestTool(t, session, "tasking_ux_create_tasks", map[string]any{
		"report_id": report.ID, "parent_id": parent.ID, "min_severity": "medium", "dry_run": false,
	}, &repeated)
	if len(repeated.Created) != 0 || len(repeated.Duplicates) != 1 || repeated.Duplicates[0].EntityID != entity.ID || repeated.Duplicates[0].State != domain.StateReady {
		t.Fatalf("repeat = %#v", repeated)
	}

	errorReport := uxCreateReport("RPT-ERROR", []ux.Finding{uxFinding("FND-error", "critical", "fp-error")})
	if _, err := ux.NewStore(root).Save(errorReport); err != nil {
		t.Fatal(err)
	}
	var failed mcpserver.UXCreateTasksOutput
	callTestTool(t, session, "tasking_ux_create_tasks", map[string]any{
		"report_id": errorReport.ID, "parent_id": epic.ID, "min_severity": "low", "dry_run": false,
	}, &failed)
	if len(failed.Created) != 0 || len(failed.Conflicts) != 1 || !strings.Contains(failed.Conflicts[0].Error, "invalid parent") {
		t.Fatalf("creation conflict = %#v", failed)
	}
	if _, err := ux.NewStore(root).Load(errorReport.ID); err != nil {
		t.Fatalf("report was lost: %v", err)
	}
	currentDone, _ := entityService.Get(done.ID)
	currentDeleted, _ := entityService.Get(deleted.ID)
	if currentDone.CompletedAt == nil || currentDeleted.DeletedAt == nil {
		t.Fatal("create tasks reopened or restored conflicts automatically")
	}
	var mutation mcpserver.MutationOutput
	callTestTool(t, session, "tasking_reopen", map[string]any{"id": done.ID}, &mutation)
	callTestTool(t, session, "tasking_restore", map[string]any{"id": deleted.ID}, &mutation)
	var restored mcpserver.UXCreateTasksOutput
	callTestTool(t, session, "tasking_ux_create_tasks", map[string]any{
		"report_id": report.ID, "parent_id": parent.ID, "min_severity": "medium", "dry_run": false,
	}, &restored)
	if len(restored.Created) != 0 || len(restored.Conflicts) != 0 || len(restored.Duplicates) != 3 {
		t.Fatalf("duplicates after explicit reopen/restore = %#v", restored)
	}
}

func uxFinding(id, severity, fingerprint string) ux.Finding {
	return ux.Finding{
		ID: id, Origin: ux.FindingOriginAgent, Category: "usability", Severity: severity,
		ScenarioID: "scenario", Screen: "main", Expected: "Expected " + id,
		Actual: "Actual " + id, Impact: "Impact " + id, Suggestion: "Suggestion " + id,
		EvidenceIDs: []string{"action-log"}, Fingerprint: fingerprint,
	}
}

func uxCreateReport(id string, findings []ux.Finding) ux.Report {
	now := time.Now().UTC()
	return ux.Report{
		ID: id, ReportVersion: ux.CurrentReportVersion, PersonaID: "newcomer", ScenarioID: "scenario",
		ScenarioVersion: ux.CurrentScenarioVersion, FixtureVersion: ux.CurrentFixtureVersion, RulesVersion: ux.CurrentRulesVersion,
		StartedAt: now, FinishedAt: now, Summary: "Summary", EndReason: "finished",
		Steps: []ux.Step{}, Findings: findings, Evidence: []ux.Evidence{{ID: "action-log", Kind: "steps"}},
		Events: []ux.ServiceEvent{}, Criteria: []ux.CriterionResult{},
	}
}
