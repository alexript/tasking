package service

import (
	"testing"

	"github.com/alexript/tasking/internal/ux"
)

func TestCreateUXBaselineUsesArchivedResources(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedUXReferencesProject(t, svc)

	report := testUXCommitReport("RPT-ARCHIVE")
	report.ScenarioID = "explore"
	if _, err := ux.NewStore(svc.Root()).Save(report); err != nil {
		t.Fatal(err)
	}
	if err := svc.ArchiveUXResource(t.Context(), ".tasking/ux/personas/newcomer.yaml"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ArchiveUXResource(t.Context(), ".tasking/ux/scenarios/explore.yaml"); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.CreateUXBaseline(t.Context(), "archived", report.ID, false); err != nil {
		t.Fatalf("baseline from archived resources must succeed: %v", err)
	}
	if !svc.UXBaselineExists("archived") {
		t.Fatal("baseline missing after creation")
	}
}
