package ux

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/state"
)

func TestStoreRoundTripPreservesSourceProject(t *testing.T) {
	root := t.TempDir()
	projectRoot := filepath.Join(root, "project")
	stateHome := filepath.Join(root, "state")
	t.Setenv("XDG_STATE_HOME", stateHome)
	entityPath := filepath.Join(projectRoot, ".tasking", "entities", "source.md")
	configPath := filepath.Join(projectRoot, ".tasking", "config.yaml")
	writeTestFile(t, entityPath, []byte("source entity\n"))
	writeTestFile(t, configPath, []byte("theme: default\n"))

	report := storeTestReport()
	store := NewStore(projectRoot)
	paths, err := store.Save(report)
	if err != nil {
		t.Fatalf("Save(): %v", err)
	}
	if paths.Directory != filepath.Join(stateHome, "tasking", "projects", projectStateHash(projectRoot), "ux", "runs", report.ID) {
		t.Fatalf("Save() directory = %q", paths.Directory)
	}
	for _, path := range []string{
		paths.ReportJSON, paths.ReportMarkdown, paths.StepsJSONL,
		filepath.Join(paths.Directory, "events.jsonl"),
		filepath.Join(paths.Directory, "screens", "initial.json"),
		filepath.Join(paths.Directory, "screens", "step-000001-before.json"),
		filepath.Join(paths.Directory, "screens", "step-000001-after.json"),
		filepath.Join(paths.Directory, "screens", "final.json"),
	} {
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Errorf("artifact %s: info=%v error=%v", path, info, err)
		}
	}

	loaded, err := store.Load(report.ID)
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	expected := expectedStoredReport(t, report)
	if !reflect.DeepEqual(loaded, expected) {
		t.Fatalf("Load() report mismatch\ngot:  %#v\nwant: %#v", loaded, expected)
	}
	assertFileContent(t, entityPath, []byte("source entity\n"))
	assertFileContent(t, configPath, []byte("theme: default\n"))
	if _, err := os.Stat(filepath.Join(projectRoot, ".tasking", "ux")); !os.IsNotExist(err) {
		t.Fatalf("source .tasking/ux was created: %v", err)
	}
	markdown, err := os.ReadFile(paths.ReportMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(markdown), stateHome) || !strings.Contains(string(markdown), "input_without_label") {
		t.Fatalf("report.md contains temporary paths or misses findings:\n%s", markdown)
	}
}

func TestStoreRepeatedSaveDoesNotRewriteArtifacts(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	report := storeTestReport()
	paths, err := store.Save(report)
	if err != nil {
		t.Fatal(err)
	}
	before := snapshotFiles(t, paths.Directory)
	time.Sleep(20 * time.Millisecond)
	if _, err := store.Save(report); err != nil {
		t.Fatalf("second Save(): %v", err)
	}
	after := snapshotFiles(t, paths.Directory)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("second Save() changed files\nbefore: %#v\nafter:  %#v", before, after)
	}
	loaded, err := store.Load(report.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save(loaded); err != nil {
		t.Fatalf("Save(loaded): %v", err)
	}
	assertNoTemporaryFiles(t, paths.Directory)
}

func TestStoreConcurrentSavesPublishConsistentGeneration(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	projectRoot := filepath.Join(root, "project")
	const writers = 6
	errors := make(chan error, writers)
	for i := 0; i < writers; i++ {
		go func() {
			report := storeTestReport()
			report.Summary = fmt.Sprintf("generation-%d", i)
			_, err := NewStore(projectRoot).Save(report)
			errors <- err
		}()
	}
	for i := 0; i < writers; i++ {
		if err := <-errors; err != nil {
			t.Fatalf("concurrent Save(): %v", err)
		}
	}
	loaded, err := NewStore(projectRoot).Load("RPT-1")
	if err != nil {
		t.Fatalf("Load() after concurrent saves: %v", err)
	}
	if !strings.HasPrefix(loaded.Summary, "generation-") {
		t.Fatalf("loaded summary = %q", loaded.Summary)
	}
	assertNoTemporaryFiles(t, filepath.Dir(storePaths(t, NewStore(projectRoot), loaded.ID).ReportJSON))
}

func TestStoreChangedSaveRemovesStaleArtifactsAndEvidence(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	paths, err := store.Save(storeTestReport())
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load("RPT-1")
	if err != nil {
		t.Fatal(err)
	}
	loaded.Steps = nil
	if _, err := store.Save(loaded); err != nil {
		t.Fatalf("Save(changed): %v", err)
	}
	for _, relative := range []string{"screens/step-000001-before.json", "screens/step-000001-after.json"} {
		if _, err := os.Stat(filepath.Join(paths.Directory, filepath.FromSlash(relative))); !os.IsNotExist(err) {
			t.Errorf("stale artifact %s remains: %v", relative, err)
		}
	}
	reloaded, err := store.Load("RPT-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, evidence := range reloaded.Evidence {
		if strings.HasPrefix(evidence.ID, "screen-step-") {
			t.Errorf("stale generated evidence remains: %#v", evidence)
		}
	}
}

func TestStoreRequiresFileBackedEvidenceInput(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	report := storeTestReport()
	report.Evidence[0].Path = "screens/missing.json"
	if _, err := store.Save(report); err == nil || !strings.Contains(err.Error(), "was not supplied") {
		t.Fatalf("Save() incomplete evidence error = %v", err)
	}
}

func TestStoreRejectsSymlinkedRun(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	paths := storePaths(t, store, "RPT-1")
	if err := os.MkdirAll(filepath.Dir(paths.Directory), 0o755); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(root, "external")
	if err := os.MkdirAll(external, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, paths.Directory); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := store.Save(storeTestReport()); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("Save() symlink error = %v", err)
	}
	if _, err := store.Load("RPT-1"); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("Load() symlink error = %v", err)
	}
	if entries, err := os.ReadDir(external); err != nil || len(entries) != 0 {
		t.Fatalf("external directory modified: entries=%v error=%v", entries, err)
	}
}

func TestStoreRejectsCorruptedArtifacts(t *testing.T) {
	tests := []struct {
		name    string
		corrupt func(*testing.T, ReportPaths)
		want    string
	}{
		{name: "malformed report", corrupt: func(t *testing.T, paths ReportPaths) {
			writeTestFile(t, paths.ReportJSON, []byte("{"))
		}, want: "decode report"},
		{name: "unknown report field", corrupt: func(t *testing.T, paths ReportPaths) {
			data, err := os.ReadFile(paths.ReportJSON)
			if err != nil {
				t.Fatal(err)
			}
			data = bytes.TrimSpace(data)
			data = append(data[:len(data)-1], []byte(",\"unknown\":true}")...)
			writeTestFile(t, paths.ReportJSON, data)
		}, want: "unknown field"},
		{name: "duplicate report field", corrupt: func(t *testing.T, paths ReportPaths) {
			data, err := os.ReadFile(paths.ReportJSON)
			if err != nil {
				t.Fatal(err)
			}
			data = bytes.Replace(data, []byte("{"), []byte("{\n  \"id\": \"RPT-1\","), 1)
			writeTestFile(t, paths.ReportJSON, data)
		}, want: "duplicate JSON object key"},
		{name: "mismatched report id", corrupt: func(t *testing.T, paths ReportPaths) {
			data, err := os.ReadFile(paths.ReportJSON)
			if err != nil {
				t.Fatal(err)
			}
			data = bytes.Replace(data, []byte(`"id": "RPT-1"`), []byte(`"id": "RPT-OTHER"`), 1)
			writeTestFile(t, paths.ReportJSON, data)
		}, want: "does not match"},
		{name: "steps mismatch", corrupt: func(t *testing.T, paths ReportPaths) {
			writeTestFile(t, paths.StepsJSONL, []byte("{}\n"))
		}, want: "steps.jsonl"},
		{name: "missing steps", corrupt: func(t *testing.T, paths ReportPaths) {
			if err := os.Remove(paths.StepsJSONL); err != nil {
				t.Fatal(err)
			}
		}, want: "steps.jsonl"},
		{name: "events mismatch", corrupt: func(t *testing.T, paths ReportPaths) {
			writeTestFile(t, filepath.Join(paths.Directory, "events.jsonl"), []byte("corrupt\n"))
		}, want: "events.jsonl"},
		{name: "markdown mismatch", corrupt: func(t *testing.T, paths ReportPaths) {
			writeTestFile(t, paths.ReportMarkdown, []byte("corrupt\n"))
		}, want: "report.md"},
		{name: "snapshot mismatch", corrupt: func(t *testing.T, paths ReportPaths) {
			writeTestFile(t, filepath.Join(paths.Directory, "screens", "step-000001-after.json"), []byte("{}\n"))
		}, want: "step-000001-after.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
			store := NewStore(filepath.Join(root, "project"))
			report := storeTestReport()
			paths, err := store.Save(report)
			if err != nil {
				t.Fatal(err)
			}
			tt.corrupt(t, paths)
			if _, err := store.Load(report.ID); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Load() error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestStoreRejectsInvalidIDsAndReports(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	for _, id := range []string{"", "../other", "a/b", `a\\b`, "CON", "nul.txt", "COM1", "report.", "report name"} {
		if _, err := store.Paths(id); err == nil {
			t.Errorf("Paths(%q) accepted unsafe id", id)
		}
		if _, err := store.Load(id); err == nil {
			t.Errorf("Load(%q) accepted unsafe id", id)
		}
	}
	if _, err := store.Save(Report{}); err == nil || !strings.Contains(err.Error(), "validate report") {
		t.Fatalf("Save(invalid) error = %v", err)
	}
}

func TestStoreEvidenceChecksumMismatch(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	report := storeTestReport()
	paths, err := store.Save(report)
	if err != nil {
		t.Fatal(err)
	}
	var stored Report
	data, err := os.ReadFile(paths.ReportJSON)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &stored); err != nil {
		t.Fatal(err)
	}
	for i := range stored.Evidence {
		if stored.Evidence[i].ID == "snapshot-after" {
			stored.Evidence[i].Path = "external.txt"
			stored.Evidence[i].SHA256 = digestBytes([]byte("expected"))
		}
	}
	writeTestFile(t, paths.ReportJSON, mustMarshalReport(t, stored))
	writeTestFile(t, paths.ReportMarkdown, renderReportMarkdown(stored.Canonical()))
	writeTestFile(t, filepath.Join(paths.Directory, "external.txt"), []byte("actual"))
	if _, err := store.Load(report.ID); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("Load() checksum error = %v", err)
	}
}

func TestStoreLoadRejectsMissingEvidence(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	paths, err := store.Save(storeTestReport())
	if err != nil {
		t.Fatal(err)
	}
	var stored Report
	data, err := os.ReadFile(paths.ReportJSON)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &stored); err != nil {
		t.Fatal(err)
	}
	for i := range stored.Evidence {
		if stored.Evidence[i].ID == "snapshot-after" {
			stored.Evidence[i].Path = "missing.txt"
			stored.Evidence[i].SHA256 = digestBytes([]byte("missing"))
		}
	}
	writeTestFile(t, paths.ReportJSON, mustMarshalReport(t, stored))
	writeTestFile(t, paths.ReportMarkdown, renderReportMarkdown(stored.Canonical()))
	if _, err := store.Load("RPT-1"); err == nil || !strings.Contains(err.Error(), "is missing") {
		t.Fatalf("Load() missing evidence error = %v", err)
	}
}

type fileSnapshot struct {
	Content []byte
	ModTime time.Time
	Mode    os.FileMode
}

func snapshotFiles(t *testing.T, directory string) map[string]fileSnapshot {
	t.Helper()

	result := map[string]fileSnapshot{}
	err := filepath.WalkDir(directory, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		result[path] = fileSnapshot{Content: content, ModTime: info.ModTime(), Mode: info.Mode()}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func assertNoTemporaryFiles(t *testing.T, directory string) {
	t.Helper()

	files := snapshotFiles(t, directory)
	for path := range files {
		name := filepath.Base(path)
		if strings.HasPrefix(name, ".tasking-") || strings.HasSuffix(name, ".tmp") {
			t.Errorf("temporary file remains: %s", path)
		}
	}
}

func storeTestReport() Report {
	report := validReport()
	for i := range report.Evidence {
		report.Evidence[i].Path = ""
		report.Evidence[i].SHA256 = ""
	}
	report.InitialSnapshot = validSnapshot("main")
	report.FinalSnapshot = validSnapshot("main")
	report.Steps[0].Before = validSnapshot("main")
	report.Events = []ServiceEvent{
		{Sequence: 1, Timestamp: report.StartedAt, Operation: "start", Success: true},
		{Sequence: 2, Timestamp: report.FinishedAt, Operation: "finish", Success: true},
	}
	return report
}

func expectedStoredReport(t *testing.T, report Report) Report {
	t.Helper()

	expected := report.Canonical()
	snapshots, err := snapshotArtifacts(expected)
	if err != nil {
		t.Fatal(err)
	}
	steps, err := encodeSteps(expected.Steps)
	if err != nil {
		t.Fatal(err)
	}
	events, err := encodeEvents(expected.Events)
	if err != nil {
		t.Fatal(err)
	}
	addArtifactEvidence(&expected, snapshots, steps, events)
	return expected.Canonical()
}

func projectStateHash(projectRoot string) string {
	return filepath.Base(state.ProjectDirectory(projectRoot))
}

func storePaths(t *testing.T, store *Store, id string) ReportPaths {
	t.Helper()

	paths, err := store.Paths(id)
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

func mustMarshalReport(t *testing.T, report Report) []byte {
	t.Helper()

	data, err := marshalReportJSON(report)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func writeTestFile(t *testing.T, path string, data []byte) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertFileContent(t *testing.T, path string, expected []byte) {
	t.Helper()

	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, expected) {
		t.Fatalf("%s = %q, want %q", path, actual, expected)
	}
}
