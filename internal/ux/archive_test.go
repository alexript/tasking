package ux

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func archiveReport(t *testing.T, stateHome string, report Report) (string, []byte) {
	t.Helper()

	t.Setenv("XDG_STATE_HOME", stateHome)
	store := NewStore(filepath.Join(stateHome, "project"))
	paths, err := store.Save(report)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(paths.Archive)
	if err != nil {
		t.Fatal(err)
	}
	return paths.Archive, data
}

func TestStoreArchiveIsDeterministic(t *testing.T) {
	report := storeTestReport()
	_, first := archiveReport(t, t.TempDir(), report)
	secondPath, second := archiveReport(t, t.TempDir(), report)
	if !bytes.Equal(first, second) {
		t.Fatal("two saves of the same report produced different archive bytes")
	}
	reader, err := zip.OpenReader(secondPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	previous := ""
	for _, entry := range reader.File {
		if previous != "" && entry.Name <= previous {
			t.Fatalf("archive entries are not strictly ordered at %s", entry.Name)
		}
		previous = entry.Name
		if !entry.Modified.Equal(archiveTimestamp) {
			t.Errorf("entry %s has modified time %v, want %v", entry.Name, entry.Modified, archiveTimestamp)
		}
		if got := entry.FileInfo().Mode().Perm(); got != archiveEntryMode {
			t.Errorf("entry %s has mode %v, want %v", entry.Name, got, archiveEntryMode)
		}
		if entry.Method != zip.Deflate {
			t.Errorf("entry %s uses method %d, want deflate", entry.Name, entry.Method)
		}
	}
}

func TestStoreArchiveIsSmallerThanPlainText(t *testing.T) {
	report := storeTestReport()
	for index := range report.Steps {
		report.Steps[index].Expectation = strings.Repeat("The same long expectation text repeats many times. ", 40)
		report.Steps[index].StateChanges = nil
	}
	path, archive := archiveReport(t, t.TempDir(), report)
	entries := archiveEntries(t, path)
	plain := 0
	for _, data := range entries {
		plain += len(data)
	}
	if plain-len(archive) < 1024 {
		t.Fatalf("archive size %d barely shrinks %d bytes of artifacts", len(archive), plain)
	}
}

func TestStoreRejectsUnsafeArchiveEntries(t *testing.T) {
	for _, name := range []string{"../evil.json", "/etc/passwd", "C:/evil.json", "screens/..", "a\\b.json", "screens/", ".", ""} {
		if err := validateArchiveEntryName(name); err == nil {
			t.Errorf("validateArchiveEntryName(%q) accepted unsafe name", name)
		}
	}
	for _, name := range []string{"report.json", "screens/initial.json", "manifest.json"} {
		if err := validateArchiveEntryName(name); err != nil {
			t.Errorf("validateArchiveEntryName(%q) rejected safe name: %v", name, err)
		}
	}
	stateHome := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateHome)
	store := NewStore(filepath.Join(stateHome, "project"))
	paths, err := store.Save(storeTestReport())
	if err != nil {
		t.Fatal(err)
	}
	rebuildArchive(t, paths.Archive, func(files map[string][]byte) {
		files["../evil.json"] = []byte("{}\n")
	})
	if _, err := store.Load("RPT-1"); err == nil || !strings.Contains(err.Error(), "unsafe") {
		t.Fatalf("Load() error = %v, want unsafe entry rejection", err)
	}
}

func TestStoreRejectsSymlinkArchiveEntry(t *testing.T) {
	stateHome := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateHome)
	store := NewStore(filepath.Join(stateHome, "project"))
	paths, err := store.Save(storeTestReport())
	if err != nil {
		t.Fatal(err)
	}
	reader, err := zip.OpenReader(paths.Archive)
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string][]byte, len(reader.File))
	for _, entry := range reader.File {
		if entry.Name == archiveManifestName {
			continue
		}
		stream, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := readAllLimited(stream)
		stream.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name] = data
	}
	reader.Close()
	manifest := buildArchiveManifest("RPT-1", files)
	manifestData, err := marshalArchiveManifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	files["manifest.json"] = manifestData
	target := filepath.Join(filepath.Dir(paths.Archive), ".tasking-symlink.zip")
	file, err := os.Create(target)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	names := sortedArchiveNames(files)
	for _, name := range names {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: archiveTimestamp}
		if name == "screens/initial.json" {
			header.SetMode(os.ModeSymlink | 0o777)
		} else {
			header.SetMode(archiveEntryMode)
		}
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
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(target, paths.Archive); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load("RPT-1"); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("Load() error = %v, want symlink entry rejection", err)
	}
}

func TestStoreRejectsOversizedArchiveEntries(t *testing.T) {
	stateHome := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateHome)
	store := NewStore(filepath.Join(stateHome, "project"))
	paths, err := store.Save(storeTestReport())
	if err != nil {
		t.Fatal(err)
	}
	inflateEntrySize(t, paths.Archive, "events.jsonl", archiveMaxEntrySize+1)
	if _, err := store.Load("RPT-1"); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("Load() error = %v, want size limit rejection", err)
	}
}

func TestStoreRejectsTooManyArchiveEntries(t *testing.T) {
	stateHome := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateHome)
	store := NewStore(filepath.Join(stateHome, "project"))
	paths, err := store.Save(storeTestReport())
	if err != nil {
		t.Fatal(err)
	}
	reader, err := zip.OpenReader(paths.Archive)
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string][]byte, len(reader.File))
	for _, entry := range reader.File {
		if entry.Name == archiveManifestName {
			continue
		}
		stream, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := readAllLimited(stream)
		stream.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name] = data
	}
	reader.Close()
	for index := 0; index <= archiveMaxEntries; index++ {
		files[fmt.Sprintf("screens/bulk-%06d.json", index)] = []byte("{}\n")
	}
	if err := rewriteArchive(paths.Archive, files); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load("RPT-1"); err == nil || !strings.Contains(err.Error(), "entries") {
		t.Fatalf("Load() error = %v, want entry count rejection", err)
	}
}

func TestStoreLoadReportsMissingReport(t *testing.T) {
	stateHome := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateHome)
	store := NewStore(filepath.Join(stateHome, "project"))
	if err := os.MkdirAll(filepath.Join(stateHome, "tasking", "projects", projectStateHash(filepath.Join(stateHome, "project")), "ux", "runs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Load("RPT-1"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("Load() error = %v, want not found", err)
	}
}

func TestOpenReportArtifactsReadsSingleEntry(t *testing.T) {
	stateHome := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateHome)
	store := NewStore(filepath.Join(stateHome, "project"))
	report := storeTestReport()
	paths, err := store.Save(report)
	if err != nil {
		t.Fatal(err)
	}
	artifacts, err := openReportArtifacts(filepath.Dir(paths.Archive), report.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer artifacts.close()
	if len(artifacts.names) != 9 {
		t.Fatalf("artifact names = %v", artifacts.names)
	}
	data, err := artifacts.read("report.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# UX report "+report.ID) {
		t.Fatalf("report.md = %q", data)
	}
	if _, err := artifacts.read("../escape.json"); err == nil || !strings.Contains(err.Error(), "not a clean relative path") {
		t.Fatalf("read() traversal error = %v", err)
	}
}

func inflateEntrySize(t *testing.T, path, name string, declared uint64) {
	t.Helper()

	reader, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	files := make(map[string][]byte, len(reader.File))
	headers := make(map[string]*zip.FileHeader, len(reader.File))
	for _, entry := range reader.File {
		if entry.Name == archiveManifestName {
			continue
		}
		stream, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := readAllLimited(stream)
		stream.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name] = data
		headers[entry.Name] = &entry.FileHeader
	}
	reader.Close()
	target := filepath.Join(filepath.Dir(path), ".tasking-inflated.zip")
	file, err := os.Create(target)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for _, name := range sortedArchiveNames(files) {
		header := headers[name]
		if name == "events.jsonl" {
			forged := *header
			forged.UncompressedSize64 = declared
			forged.CompressedSize64 = uint64(len(files[name]))
			raw, err := writer.CreateRaw(&forged)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := raw.Write(files[name]); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := writeArchiveEntry(writer, name, files[name]); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(target, path); err != nil {
		t.Fatal(err)
	}
}

func sortedArchiveNames(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func readAllLimited(stream io.Reader) ([]byte, error) {
	return io.ReadAll(io.LimitReader(stream, archiveMaxEntrySize+1))
}
