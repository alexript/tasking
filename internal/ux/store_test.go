package ux

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/alexript/tasking/internal/storage"
	"io"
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
	entityPath := filepath.Join(projectRoot, storage.ProjectDirName, storage.EntitiesDirName, "source.md")
	configPath := filepath.Join(projectRoot, storage.ProjectDirName, storage.ConfigFileName)
	writeTestFile(t, entityPath, []byte("source entity\n"))
	writeTestFile(t, configPath, []byte("theme: default\n"))

	report := storeTestReport()
	store := NewStore(projectRoot)
	paths, err := store.Save(report)
	if err != nil {
		t.Fatalf("Save(): %v", err)
	}
	expectedArchive := filepath.Join(stateHome, "tasking", "projects", projectStateHash(projectRoot), "ux", "runs", report.ID+".zip")
	if paths.Archive != expectedArchive {
		t.Fatalf("Save() archive = %q, want %q", paths.Archive, expectedArchive)
	}
	if paths.ReportJSON != "report.json" || paths.ReportMarkdown != "report.md" || paths.StepsJSONL != "steps.jsonl" {
		t.Fatalf("Save() entry names = %#v", paths)
	}
	entries := archiveEntries(t, paths.Archive)
	for _, name := range []string{
		"manifest.json", "report.json", "report.md", "steps.jsonl", "events.jsonl",
		"screens/initial.json", "screens/step-000001-before.json", "screens/step-000001-after.json", "screens/final.json",
	} {
		if data, ok := entries[name]; !ok || len(data) == 0 {
			t.Errorf("artifact %s missing or empty in archive", name)
		}
	}
	if len(entries) != 9 {
		t.Errorf("archive contains %d entries, want 9", len(entries))
	}
	verifyArchiveManifest(t, paths.Archive, report.ID)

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
	if _, err := os.Stat(filepath.Join(projectRoot, storage.ProjectDirName, storage.UXDirName)); !os.IsNotExist(err) {
		t.Fatalf("source .tasking/ux was created: %v", err)
	}
	markdown := entries["report.md"]
	if strings.Contains(string(markdown), stateHome) || !strings.Contains(string(markdown), "input_without_label") {
		t.Fatalf("report.md contains temporary paths or misses findings:\n%s", markdown)
	}
}

func TestStoreRepeatedSaveDoesNotRewriteArchive(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	report := storeTestReport()
	paths, err := store.Save(report)
	if err != nil {
		t.Fatal(err)
	}
	before := archiveSnapshot(t, paths.Archive)
	time.Sleep(20 * time.Millisecond)
	if _, err := store.Save(report); err != nil {
		t.Fatalf("second Save(): %v", err)
	}
	after := archiveSnapshot(t, paths.Archive)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("second Save() changed the archive\nbefore: %#v\nafter:  %#v", before, after)
	}
	loaded, err := store.Load(report.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save(loaded); err != nil {
		t.Fatalf("Save(loaded): %v", err)
	}
	assertNoTemporaryFiles(t, filepath.Dir(paths.Archive))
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
	store := NewStore(projectRoot)
	loaded, err := store.Load("RPT-1")
	if err != nil {
		t.Fatalf("Load() after concurrent saves: %v", err)
	}
	if !strings.HasPrefix(loaded.Summary, "generation-") {
		t.Fatalf("loaded summary = %q", loaded.Summary)
	}
	paths := storePaths(t, store, loaded.ID)
	verifyArchiveManifest(t, paths.Archive, loaded.ID)
	assertNoTemporaryFiles(t, filepath.Dir(paths.Archive))
}

func TestStoreChangedSaveRemovesStaleArtifactsAndEvidence(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	_, err := store.Save(storeTestReport())
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load("RPT-1")
	if err != nil {
		t.Fatal(err)
	}
	loaded.Steps = nil
	paths, err := store.Save(loaded)
	if err != nil {
		t.Fatalf("Save(changed): %v", err)
	}
	entries := archiveEntries(t, paths.Archive)
	for _, relative := range []string{"screens/step-000001-before.json", "screens/step-000001-after.json"} {
		if _, ok := entries[relative]; ok {
			t.Errorf("stale artifact %s remains in archive", relative)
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

func TestStoreMigratesLegacyDirectoryOnSave(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	paths, err := store.Save(storeTestReport())
	if err != nil {
		t.Fatal(err)
	}
	legacyDirectory := filepath.Join(filepath.Dir(paths.Archive), "RPT-1")
	extractArchive(t, paths.Archive, legacyDirectory)
	if err := os.Remove(paths.Archive); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load("RPT-1")
	if err != nil {
		t.Fatalf("Load() legacy directory: %v", err)
	}
	if _, err := os.Stat(paths.Archive); !os.IsNotExist(err) {
		t.Fatalf("archive recreated without Save: %v", err)
	}
	if _, err := store.Save(loaded); err != nil {
		t.Fatalf("Save() migration: %v", err)
	}
	if _, err := os.Stat(paths.Archive); err != nil {
		t.Fatalf("migrated archive: %v", err)
	}
	if _, err := os.Stat(legacyDirectory); !os.IsNotExist(err) {
		t.Fatalf("legacy directory remains: %v", err)
	}
	if _, err := store.Load("RPT-1"); err != nil {
		t.Fatalf("Load() after migration: %v", err)
	}
	assertNoTemporaryFiles(t, filepath.Dir(paths.Archive))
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
	if err := os.MkdirAll(filepath.Dir(paths.Archive), 0o755); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(root, "external")
	if err := os.MkdirAll(external, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, paths.Archive); err != nil {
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

func TestStoreRejectsSymlinkedLegacyDirectory(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	paths := storePaths(t, store, "RPT-1")
	if err := os.MkdirAll(filepath.Dir(paths.Archive), 0o755); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(root, "external")
	if err := os.MkdirAll(external, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(filepath.Dir(paths.Archive), "RPT-1")); err != nil {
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
			rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
				files["report.json"] = []byte("{")
			})
		}, want: "decode report"},
		{name: "unknown report field", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
				data := bytes.TrimSpace(files["report.json"])
				files["report.json"] = append(data[:len(data)-1], []byte(",\"unknown\":true}")...)
			})
		}, want: "unknown field"},
		{name: "duplicate report field", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
				files["report.json"] = bytes.Replace(files["report.json"], []byte("{"), []byte("{\n  \"id\": \"RPT-1\","), 1)
			})
		}, want: "duplicate JSON object key"},
		{name: "mismatched report id", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
				files["report.json"] = bytes.Replace(files["report.json"], []byte(`"id": "RPT-1"`), []byte(`"id": "RPT-OTHER"`), 1)
			})
		}, want: "does not match"},
		{name: "steps mismatch", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
				files["steps.jsonl"] = []byte("{}\n")
			})
		}, want: "steps.jsonl"},
		{name: "missing steps", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
				delete(files, "steps.jsonl")
			})
		}, want: "steps.jsonl"},
		{name: "events mismatch", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
				files["events.jsonl"] = []byte("corrupt\n")
			})
		}, want: "events.jsonl"},
		{name: "markdown mismatch", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
				files["report.md"] = []byte("corrupt\n")
			})
		}, want: "report.md"},
		{name: "snapshot mismatch", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
				files["screens/step-000001-after.json"] = []byte("{}\n")
			})
		}, want: "step-000001-after.json"},
		{name: "manifest checksum mismatch", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchiveKeepingManifest(t, paths.Archive, func(files map[string][]byte) {
				files["events.jsonl"] = []byte("corrupt\n")
			})
		}, want: "manifest checksum mismatch"},
		{name: "missing manifest", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchiveKeepingManifest(t, paths.Archive, func(files map[string][]byte) {
				delete(files, "manifest.json")
			})
		}, want: "manifest.json is missing"},
		{name: "manifest schema", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchiveWithManifest(t, paths.Archive, func(manifest *ArchiveManifest) {
				manifest.Schema = 99
			})
		}, want: "unknown manifest schema"},
		{name: "manifest report id", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchiveWithManifest(t, paths.Archive, func(manifest *ArchiveManifest) {
				manifest.ReportID = "RPT-OTHER"
			})
		}, want: "does not match requested id"},
		{name: "unlisted archive entry", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchiveKeepingManifest(t, paths.Archive, func(files map[string][]byte) {
				files["screens/extra.json"] = []byte("{}\n")
			})
		}, want: "not listed in the manifest"},
		{name: "manifest lists missing file", corrupt: func(t *testing.T, paths ReportPaths) {
			rebuildArchiveWithManifest(t, paths.Archive, func(manifest *ArchiveManifest) {
				manifest.Files = append(manifest.Files, ArchiveFile{Path: "screens/ghost.json", Size: 2, SHA256: digestBytes([]byte("{}"))})
			})
		}, want: "manifest file screens/ghost.json is missing"},
		{name: "truncated archive", corrupt: func(t *testing.T, paths ReportPaths) {
			data, err := os.ReadFile(paths.Archive)
			if err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, paths.Archive, data[:len(data)/2])
		}, want: "corrupt"},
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

func TestStoreEvidenceChecksumMismatch(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	report := storeTestReport()
	paths, err := store.Save(report)
	if err != nil {
		t.Fatal(err)
	}
	rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
		var stored Report
		if err := json.Unmarshal(files["report.json"], &stored); err != nil {
			t.Fatal(err)
		}
		for i := range stored.Evidence {
			if stored.Evidence[i].ID == "snapshot-after" {
				stored.Evidence[i].Path = "external.txt"
				stored.Evidence[i].SHA256 = digestBytes([]byte("expected"))
			}
		}
		files["report.json"] = mustMarshalReport(t, stored)
		files["report.md"] = renderReportMarkdown(stored.Canonical())
		files["external.txt"] = []byte("actual")
	})
	if _, err := store.Load(report.ID); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("Load() checksum error = %v", err)
	}
	_ = paths
}

func TestStoreLoadRejectsMissingEvidence(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "state"))
	store := NewStore(filepath.Join(root, "project"))
	report := storeTestReport()
	paths, err := store.Save(report)
	if err != nil {
		t.Fatal(err)
	}
	rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
		var stored Report
		if err := json.Unmarshal(files["report.json"], &stored); err != nil {
			t.Fatal(err)
		}
		for i := range stored.Evidence {
			if stored.Evidence[i].ID == "snapshot-after" {
				stored.Evidence[i].Path = "missing.txt"
				stored.Evidence[i].SHA256 = digestBytes([]byte("missing"))
			}
		}
		files["report.json"] = mustMarshalReport(t, stored)
		files["report.md"] = renderReportMarkdown(stored.Canonical())
	})
	if _, err := store.Load("RPT-1"); err == nil || !strings.Contains(err.Error(), "is missing") {
		t.Fatalf("Load() missing evidence error = %v", err)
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

func archiveSnapshot(t *testing.T, path string) fileSnapshot {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return fileSnapshot{Content: content, ModTime: info.ModTime(), Mode: info.Mode()}
}

func archiveEntries(t *testing.T, path string) map[string][]byte {
	t.Helper()

	reader, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	entries := make(map[string][]byte, len(reader.File))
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
		entries[entry.Name] = data
	}
	return entries
}

func extractArchive(t *testing.T, path, directory string) {
	t.Helper()

	reader, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	for _, entry := range reader.File {
		target := filepath.Join(directory, filepath.FromSlash(entry.Name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		stream, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(stream)
		stream.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func rebuildArchive(t *testing.T, path string, mutate func(map[string][]byte)) {
	t.Helper()

	files := archiveEntries(t, path)
	mutate(files)
	delete(files, "manifest.json")
	manifest := buildArchiveManifest(strings.TrimSuffix(filepath.Base(path), ".zip"), files)
	manifestData, err := marshalArchiveManifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	files["manifest.json"] = manifestData
	if err := rewriteArchive(path, files); err != nil {
		t.Fatal(err)
	}
}

func rebuildArchiveKeepingManifest(t *testing.T, path string, mutate func(map[string][]byte)) {
	t.Helper()

	files := archiveEntries(t, path)
	manifest := files["manifest.json"]
	mutate(files)
	if manifest != nil {
		if _, kept := files["manifest.json"]; kept {
			files["manifest.json"] = manifest
		}
	}
	if err := rewriteArchive(path, files); err != nil {
		t.Fatal(err)
	}
}

func rebuildArchiveWithManifest(t *testing.T, path string, mutate func(*ArchiveManifest)) {
	t.Helper()

	files := archiveEntries(t, path)
	delete(files, "manifest.json")
	manifest := buildArchiveManifest(strings.TrimSuffix(filepath.Base(path), ".zip"), files)
	mutate(&manifest)
	manifestData, err := marshalArchiveManifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	files["manifest.json"] = manifestData
	if err := rewriteArchive(path, files); err != nil {
		t.Fatal(err)
	}
}

func rewriteArchive(path string, files map[string][]byte) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".tasking-rebuild-*.zip")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := writeArchiveEntries(temporary, files); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryPath, path)
}

func mustMarshalManifest(t *testing.T, manifest ArchiveManifest) []byte {
	t.Helper()

	data, err := marshalArchiveManifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func verifyArchiveManifest(t *testing.T, path, reportID string) {
	t.Helper()

	entries := archiveEntries(t, path)
	manifestData, ok := entries["manifest.json"]
	if !ok {
		t.Fatal("archive has no manifest")
	}
	var manifest ArchiveManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Schema != archiveSchema {
		t.Fatalf("manifest schema = %d", manifest.Schema)
	}
	if manifest.ReportID != reportID {
		t.Fatalf("manifest report id = %q, want %q", manifest.ReportID, reportID)
	}
	if len(manifest.Files) != len(entries)-1 {
		t.Fatalf("manifest lists %d files, archive has %d entries", len(manifest.Files), len(entries))
	}
	previous := ""
	for _, file := range manifest.Files {
		if file.Path == "manifest.json" {
			t.Error("manifest lists itself")
		}
		if previous != "" && file.Path <= previous {
			t.Errorf("manifest files are not strictly ordered at %s", file.Path)
		}
		previous = file.Path
		data, ok := entries[file.Path]
		if !ok {
			t.Errorf("manifest file %s is missing from archive", file.Path)
			continue
		}
		if int64(len(data)) != file.Size || digestBytes(data) != file.SHA256 {
			t.Errorf("manifest mismatch for %s", file.Path)
		}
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
