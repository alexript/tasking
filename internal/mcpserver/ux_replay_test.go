package mcpserver_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/mcpserver"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

func TestUXReplayProtocolAndCompatibility(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := storage.Initialize(root); err != nil {
		t.Fatal(err)
	}
	writeUXDefinition(t, filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.PersonasDirName, "newcomer.yaml"), "id: newcomer\nversion: 1\nname: Newcomer\n")
	scenarioPath := filepath.Join(root, storage.ProjectDirName, storage.UXDirName, storage.ScenariosDirName, "replay.yaml")
	scenario := `id: replay
version: 1
goal: Replay a form action
max_steps: 4
fixture:
  version: 1
  entities:
    - id: epic
      kind: epic
      title: Fixture epic
success_criteria:
  - id: tree_available
    description: The tree is visible
    control_id: main.entities
`
	writeUXDefinition(t, scenarioPath, scenario)
	session := connectTestServer(t, root)
	defer session.Close()
	var started mcpserver.UXStartOutput
	callTestTool(t, session, "tasking_ux_start", map[string]any{"persona_id": "newcomer", "scenario_id": "replay", "width": 80, "height": 24}, &started)
	var action mcpserver.UXActionOutput
	callTestTool(t, session, "tasking_ux_action", map[string]any{
		"session_id": started.SessionID, "expectation": "Open the form", "key": map[string]any{"key": "Insert"},
	}, &action)
	var baseline mcpserver.UXFinishOutput
	callTestTool(t, session, "tasking_ux_finish", map[string]any{
		"session_id": started.SessionID, "summary": "Baseline", "goal_achieved": false,
	}, &baseline)
	baselineData := readReportEntry(t, baseline.Paths, baseline.Paths.ReportJSON)

	var replayed mcpserver.UXReplayOutput
	callTestTool(t, session, "tasking_ux_replay", map[string]any{"report_id": baseline.ReportID}, &replayed)
	if replayed.ReportID == baseline.ReportID || replayed.ReplayOfReportID != baseline.ReportID || replayed.Steps != 1 || len(replayed.Criteria) != 1 || !replayed.Criteria[0].Same {
		t.Fatalf("replay = %#v", replayed)
	}
	current, err := ux.NewStore(root).Load(replayed.ReportID)
	if err != nil || current.ReplayOfReportID != baseline.ReportID || len(current.Steps) != 1 || current.Steps[0].Action.Key == nil {
		t.Fatalf("replayed report = %#v, %v", current, err)
	}
	afterReplay := readReportEntry(t, baseline.Paths, baseline.Paths.ReportJSON)
	if !bytes.Equal(baselineData, afterReplay) {
		t.Fatal("replay changed the baseline report")
	}

	writeUXDefinition(t, scenarioPath, strings.Replace(scenario, "version: 1", "version: 2", 1))
	incompatible := callRawTool(t, session, "tasking_ux_replay", map[string]any{"report_id": baseline.ReportID})
	assertToolError(t, incompatible, "invalid_argument", "")
	writeUXDefinition(t, scenarioPath, scenario)

	corruptReport, err := ux.NewStore(root).Load(baseline.ReportID)
	if err != nil {
		t.Fatal(err)
	}
	corruptReport.ID = "RPT-CORRUPT"
	paths, err := ux.NewStore(root).Save(corruptReport)
	if err != nil {
		t.Fatal(err)
	}
	rewriteReportArchive(t, paths.Archive, func(files map[string][]byte) {
		var changed ux.Report
		if err := json.Unmarshal(files["report.json"], &changed); err != nil {
			t.Fatal(err)
		}
		changed.Steps[0].Action.Key.Key = "UnknownKey"
		data, _ := json.MarshalIndent(changed, "", "  ")
		files["report.json"] = append(data, '\n')
		markdown := bytes.Replace(files["report.md"], []byte("key `Insert`"), []byte("key `UnknownKey`"), 1)
		files["report.md"] = markdown
		stepData, _ := json.Marshal(changed.Steps[0])
		stepData = append(stepData, '\n')
		digest := sha256.Sum256(stepData)
		for index := range changed.Evidence {
			if changed.Evidence[index].ID == "action-log" {
				changed.Evidence[index].SHA256 = fmt.Sprintf("%x", digest)
			}
		}
		data, _ = json.MarshalIndent(changed, "", "  ")
		files["report.json"] = append(data, '\n')
		files["steps.jsonl"] = stepData
	})
	corrupted := callRawTool(t, session, "tasking_ux_replay", map[string]any{"report_id": corruptReport.ID})
	assertToolError(t, corrupted, "tui_failure", "")
	verified, err := service.Open(root)
	if err != nil || len(verified.Entities()) != 0 {
		t.Fatalf("source project changed: %v", err)
	}
}

func rewriteReportArchive(t *testing.T, path string, mutate func(map[string][]byte)) {
	t.Helper()

	reader, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	var manifest ux.ArchiveManifest
	for _, entry := range reader.File {
		stream, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(stream)
		stream.Close()
		if err != nil {
			t.Fatal(err)
		}
		if entry.Name == "manifest.json" {
			if err := json.Unmarshal(data, &manifest); err != nil {
				t.Fatal(err)
			}
			continue
		}
		files[entry.Name] = data
	}
	reader.Close()
	mutate(files)
	manifest.Files = manifest.Files[:0]
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		digest := sha256.Sum256(files[name])
		manifest.Files = append(manifest.Files, ux.ArchiveFile{
			Path: name, Size: int64(len(files[name])), SHA256: hex.EncodeToString(digest[:]),
		})
	}
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	files["manifest.json"] = append(manifestData, '\n')
	names = append(names, "manifest.json")
	sort.Strings(names)
	temporary, err := os.CreateTemp(filepath.Dir(path), ".tasking-rewrite-*.zip")
	if err != nil {
		t.Fatal(err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	writer := zip.NewWriter(temporary)
	for _, name := range names {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)}
		header.SetMode(0o644)
		entry, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(files[name]); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := temporary.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		t.Fatal(err)
	}
}
