package service

import (
	"github.com/alexript/tasking/internal/storage"
	"os"
	"path/filepath"
	"testing"

	"github.com/alexript/tasking/internal/ux"
)

func seedUXReferencesProject(t *testing.T, svc *Service) {
	t.Helper()
	if err := svc.CreateUXResource(t.Context(), ".tasking/ux/personas/newcomer.yaml", []byte("id: newcomer\nversion: 1\nname: Newcomer\n")); err != nil {
		t.Fatal(err)
	}
	seedScenario(t, svc, scenarioTestYAML)
}

func TestUXReferencesIndexesBaselinesAndReports(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)
	seedUXReferencesProject(t, svc)

	first := testUXCommitReport("RPT-A")
	first.ScenarioID = "explore"
	if _, err := ux.NewStore(svc.Root()).Save(first); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateUXBaseline(t.Context(), "main", first.ID, false); err != nil {
		t.Fatal(err)
	}
	replay := testUXCommitReport("RPT-B")
	replay.ScenarioID = "explore"
	replay.PersonaID = "experienced"
	replay.ReplayOfReportID = first.ID
	if _, err := ux.NewStore(svc.Root()).Save(replay); err != nil {
		t.Fatal(err)
	}
	broken := filepath.Join(svc.Root(), storage.ProjectDirName, storage.UXDirName, storage.BaselinesDirName, "broken.json")
	if err := os.WriteFile(broken, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	refs, err := svc.UXReferences()
	if err != nil {
		t.Fatal(err)
	}
	if names := refs.BaselineNames(); len(names) != 1 || names[0] != "main" {
		t.Fatalf("baseline names = %v, want [main] with broken skipped", names)
	}
	info, ok := refs.Baseline("main")
	if !ok || info.PersonaID != "newcomer" || info.ScenarioID != "explore" || info.ReportID != "RPT-A" {
		t.Fatalf("baseline view = %+v ok=%v", info, ok)
	}

	newcomer := refs.Usages(ux.ResourcePersona, "newcomer")
	if len(newcomer) != 2 {
		t.Fatalf("newcomer usages = %d, want baseline and report", len(newcomer))
	}
	if newcomer[0].Source != ux.ReferenceBaseline || newcomer[0].Name != "main" || newcomer[0].Path != ".tasking/ux/baselines/main.json" {
		t.Fatalf("first newcomer usage = %+v", newcomer[0])
	}
	if newcomer[1].Source != ux.ReferenceReport || newcomer[1].Name != "RPT-A" {
		t.Fatalf("second newcomer usage = %+v", newcomer[1])
	}
	experienced := refs.Usages(ux.ResourcePersona, "experienced")
	if len(experienced) != 1 || experienced[0].Name != "RPT-B" || experienced[0].ReplayOf != "RPT-A" {
		t.Fatalf("experienced usages = %+v", experienced)
	}
	scenario := refs.Usages(ux.ResourceScenario, "explore")
	if len(scenario) != 3 || scenario[0].Version != ux.CurrentScenarioVersion || scenario[0].FixtureVersion != ux.CurrentFixtureVersion {
		t.Fatalf("explore usages = %+v", scenario)
	}
	if using := refs.BaselinesUsingReport("RPT-A"); len(using) != 1 || using[0] != "main" {
		t.Fatalf("baselines using RPT-A = %v", using)
	}
	if replays := refs.ReplaysOfReport("RPT-A"); len(replays) != 1 || replays[0] != "RPT-B" {
		t.Fatalf("replays of RPT-A = %v", replays)
	}
}

func TestUXReferencesEmptyProject(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	svc := newTestService(t)

	refs, err := svc.UXReferences()
	if err != nil {
		t.Fatal(err)
	}
	if len(refs.BaselineNames()) != 0 || len(refs.ReportIDs()) != 0 {
		t.Fatalf("empty project must build an empty index: %v %v", refs.BaselineNames(), refs.ReportIDs())
	}
	if usages := refs.Usages(ux.ResourceScenario, "explore"); len(usages) != 0 {
		t.Fatalf("empty project usages = %v", usages)
	}
}
