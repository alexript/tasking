package ux

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	archiveManifestName = "manifest.json"
	archiveSchema       = 1

	archiveMaxEntries   = 4096
	archiveMaxEntrySize = 64 << 20
	archiveMaxTotalSize = 512 << 20

	archiveEntryMode = 0o644
)

var archiveTimestamp = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

var (
	ErrReportNotFound = errors.New("ux report not found")
	ErrArchiveCorrupt = errors.New("ux report archive is corrupt")
	ErrArchiveUnsafe  = errors.New("ux report archive entry is unsafe")
	ErrArchiveLimit   = errors.New("ux report archive exceeds limits")
)

type ArchiveFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type ArchiveManifest struct {
	Schema   int           `json:"schema"`
	ReportID string        `json:"report_id"`
	Files    []ArchiveFile `json:"files"`
}

func buildArchiveManifest(reportID string, files map[string][]byte) ArchiveManifest {
	entries := make([]ArchiveFile, 0, len(files))
	for name, data := range files {
		entries = append(entries, ArchiveFile{Path: name, Size: int64(len(data)), SHA256: digestBytes(data)})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return ArchiveManifest{Schema: archiveSchema, ReportID: reportID, Files: entries}
}

func marshalArchiveManifest(manifest ArchiveManifest) ([]byte, error) {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode archive manifest: %w", err)
	}
	return append(data, '\n'), nil
}

func writeReportArchive(runsDirectory, reportID string, files map[string][]byte) (string, error) {
	if err := os.MkdirAll(runsDirectory, 0o755); err != nil {
		return "", fmt.Errorf("create UX runs directory: %w", err)
	}
	manifest := buildArchiveManifest(reportID, files)
	manifestData, err := marshalArchiveManifest(manifest)
	if err != nil {
		return "", err
	}
	entries := make(map[string][]byte, len(files)+1)
	for name, data := range files {
		entries[name] = data
	}
	entries[archiveManifestName] = manifestData

	staging, err := os.CreateTemp(runsDirectory, ".tasking-"+reportID+"-*.zip")
	if err != nil {
		return "", fmt.Errorf("create report archive staging file: %w", err)
	}
	stagingPath := staging.Name()
	defer os.Remove(stagingPath)
	if err := writeArchiveEntries(staging, entries); err != nil {
		staging.Close()
		return "", err
	}
	if err := staging.Sync(); err != nil {
		staging.Close()
		return "", fmt.Errorf("sync report archive: %w", err)
	}
	if err := staging.Close(); err != nil {
		return "", fmt.Errorf("close report archive: %w", err)
	}
	if err := verifyArchiveFile(stagingPath, manifest); err != nil {
		return "", err
	}
	target := filepath.Join(runsDirectory, reportID+".zip")
	if info, err := os.Lstat(target); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("report archive %s is a symlink", target)
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("report archive %s is not a regular file", target)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("stat report archive: %w", err)
	}
	if err := os.Rename(stagingPath, target); err != nil {
		return "", fmt.Errorf("publish report archive: %w", err)
	}
	if err := syncDirectory(runsDirectory); err != nil {
		return "", err
	}
	return target, nil
}

func writeArchiveEntries(file *os.File, entries map[string][]byte) error {
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	writer := zip.NewWriter(file)
	for _, name := range names {
		if err := writeArchiveEntry(writer, name, entries[name]); err != nil {
			writer.Close()
			return err
		}
	}
	return writer.Close()
}

func writeArchiveEntry(writer *zip.Writer, name string, data []byte) error {
	header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: archiveTimestamp}
	header.SetMode(archiveEntryMode)
	entry, err := writer.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("create archive entry %s: %w", name, err)
	}
	if _, err := entry.Write(data); err != nil {
		return fmt.Errorf("write archive entry %s: %w", name, err)
	}
	return nil
}

func verifyArchiveFile(path string, manifest ArchiveManifest) error {
	reader, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrArchiveCorrupt, path, err)
	}
	defer reader.Close()
	artifacts := &reportArtifacts{source: path, kind: artifactsZip, reader: reader}
	if err := artifacts.loadZipEntries(path, manifest.ReportID); err != nil {
		return err
	}
	if !reflect.DeepEqual(normalizeManifest(artifacts.manifest), normalizeManifest(manifest)) {
		return fmt.Errorf("%w: %s: manifest does not match report content", ErrArchiveCorrupt, path)
	}
	return nil
}

func normalizeManifest(manifest ArchiveManifest) ArchiveManifest {
	normalized := manifest
	normalized.Files = append([]ArchiveFile(nil), manifest.Files...)
	sort.Slice(normalized.Files, func(i, j int) bool { return normalized.Files[i].Path < normalized.Files[j].Path })
	return normalized
}

type artifactsKind int

const (
	artifactsZip artifactsKind = iota
	artifactsDirectory
)

type reportArtifacts struct {
	source    string
	kind      artifactsKind
	reader    *zip.ReadCloser
	entries   map[string]*zip.File
	names     []string
	directory string
	manifest  ArchiveManifest
}

func openReportArtifacts(runsDirectory, reportID string) (*reportArtifacts, error) {
	zipPath := filepath.Join(runsDirectory, reportID+".zip")
	if info, err := os.Lstat(zipPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("report archive %s is a symlink", zipPath)
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("report archive %s is not a regular file", zipPath)
		}
		return openZipArtifacts(zipPath, reportID)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("stat report archive: %w", err)
	}
	directory := filepath.Join(runsDirectory, reportID)
	if info, err := os.Lstat(directory); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("report directory %s is a symlink", directory)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("report path %s is not a directory", directory)
		}
		if err := rejectSymlinks(directory); err != nil {
			return nil, err
		}
		return &reportArtifacts{source: directory, kind: artifactsDirectory, directory: directory}, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("stat report directory: %w", err)
	}
	return nil, fmt.Errorf("load report %s: %w", reportID, ErrReportNotFound)
}

func openZipArtifacts(zipPath, reportID string) (*reportArtifacts, error) {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrArchiveCorrupt, zipPath, err)
	}
	artifacts := &reportArtifacts{source: zipPath, kind: artifactsZip, reader: reader}
	if err := artifacts.loadZipEntries(zipPath, reportID); err != nil {
		reader.Close()
		return nil, err
	}
	if err := artifacts.verifyManifest(); err != nil {
		reader.Close()
		return nil, err
	}
	return artifacts, nil
}

func (a *reportArtifacts) loadZipEntries(zipPath, reportID string) error {
	if len(a.reader.File) > archiveMaxEntries {
		return fmt.Errorf("%w: %s has %d entries", ErrArchiveLimit, zipPath, len(a.reader.File))
	}
	var total uint64
	a.entries = make(map[string]*zip.File, len(a.reader.File))
	for _, entry := range a.reader.File {
		if err := validateArchiveEntryName(entry.Name); err != nil {
			return fmt.Errorf("%w: %s: %v", ErrArchiveUnsafe, zipPath, err)
		}
		info := entry.FileInfo()
		if info.IsDir() {
			return fmt.Errorf("%w: %s: directory entry %s", ErrArchiveUnsafe, zipPath, entry.Name)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %s: entry %s is a symlink", ErrArchiveUnsafe, zipPath, entry.Name)
		}
		if entry.UncompressedSize64 > archiveMaxEntrySize {
			return fmt.Errorf("%w: %s: entry %s exceeds %d bytes", ErrArchiveLimit, zipPath, entry.Name, archiveMaxEntrySize)
		}
		total += entry.UncompressedSize64
		if total > archiveMaxTotalSize {
			return fmt.Errorf("%w: %s: total entry size exceeds %d bytes", ErrArchiveLimit, zipPath, archiveMaxTotalSize)
		}
		if _, duplicate := a.entries[entry.Name]; duplicate {
			return fmt.Errorf("%w: %s: duplicate entry %s", ErrArchiveCorrupt, zipPath, entry.Name)
		}
		a.entries[entry.Name] = entry
		a.names = append(a.names, entry.Name)
	}
	sort.Strings(a.names)
	manifest, err := a.loadManifest(reportID)
	if err != nil {
		return err
	}
	a.manifest = manifest
	return nil
}

func (a *reportArtifacts) loadManifest(reportID string) (ArchiveManifest, error) {
	data, err := a.read(archiveManifestName)
	if errors.Is(err, os.ErrNotExist) {
		return ArchiveManifest{}, fmt.Errorf("%w: %s: %s is missing", ErrArchiveCorrupt, a.source, archiveManifestName)
	}
	if err != nil {
		return ArchiveManifest{}, err
	}
	var manifest ArchiveManifest
	if err := decodeStrictJSON(data, &manifest); err != nil {
		return ArchiveManifest{}, fmt.Errorf("%w: %s: decode %s: %v", ErrArchiveCorrupt, a.source, archiveManifestName, err)
	}
	if manifest.Schema != archiveSchema {
		return ArchiveManifest{}, fmt.Errorf("%w: %s: unknown manifest schema %d", ErrArchiveCorrupt, a.source, manifest.Schema)
	}
	if manifest.ReportID != reportID {
		return ArchiveManifest{}, fmt.Errorf("%w: %s: manifest report id %q does not match requested id %q", ErrArchiveCorrupt, a.source, manifest.ReportID, reportID)
	}
	return manifest, nil
}

func (a *reportArtifacts) verifyManifest() error {
	seen := make(map[string]struct{}, len(a.manifest.Files))
	for _, file := range a.manifest.Files {
		if file.Path == archiveManifestName {
			return fmt.Errorf("%w: %s: manifest lists %s", ErrArchiveCorrupt, a.source, archiveManifestName)
		}
		if _, listed := seen[file.Path]; listed {
			return fmt.Errorf("%w: %s: manifest lists %s twice", ErrArchiveCorrupt, a.source, file.Path)
		}
		seen[file.Path] = struct{}{}
		data, err := a.read(file.Path)
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: %s: manifest file %s is missing", ErrArchiveCorrupt, a.source, file.Path)
		}
		if err != nil {
			return err
		}
		if int64(len(data)) != file.Size || digestBytes(data) != file.SHA256 {
			return fmt.Errorf("%w: %s: manifest checksum mismatch for %s", ErrArchiveCorrupt, a.source, file.Path)
		}
	}
	for _, name := range a.names {
		if name == archiveManifestName {
			continue
		}
		if _, listed := seen[name]; !listed {
			return fmt.Errorf("%w: %s: entry %s is not listed in the manifest", ErrArchiveCorrupt, a.source, name)
		}
	}
	return nil
}

func (a *reportArtifacts) read(name string) ([]byte, error) {
	if err := validateArchiveEntryName(name); err != nil {
		return nil, fmt.Errorf("read report artifact %s: %w", name, err)
	}
	switch a.kind {
	case artifactsZip:
		entry, ok := a.entries[name]
		if !ok {
			return nil, fmt.Errorf("read report artifact %s: %w", name, os.ErrNotExist)
		}
		stream, err := entry.Open()
		if err != nil {
			return nil, fmt.Errorf("%w: %s: open entry %s: %v", ErrArchiveCorrupt, a.source, name, err)
		}
		defer stream.Close()
		data, err := io.ReadAll(io.LimitReader(stream, archiveMaxEntrySize+1))
		if err != nil {
			return nil, fmt.Errorf("%w: %s: read entry %s: %v", ErrArchiveCorrupt, a.source, name, err)
		}
		return data, nil
	default:
		return os.ReadFile(filepath.Join(a.directory, filepath.FromSlash(name)))
	}
}

func (a *reportArtifacts) close() error {
	if a.reader != nil {
		return a.reader.Close()
	}
	return nil
}

func validateArchiveEntryName(name string) error {
	if name == "" || strings.HasSuffix(name, "/") {
		return fmt.Errorf("entry name %q is not a file", name)
	}
	if strings.ContainsRune(name, '\\') || strings.ContainsRune(name, 0) {
		return fmt.Errorf("entry name %q contains unsupported characters", name)
	}
	if strings.HasPrefix(name, "/") {
		return fmt.Errorf("entry name %q is absolute", name)
	}
	if len(name) >= 2 && name[1] == ':' {
		return fmt.Errorf("entry name %q is absolute", name)
	}
	cleaned := path.Clean(name)
	if cleaned == "." || cleaned == ".." || cleaned != name || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("entry name %q is not a clean relative path", name)
	}
	return nil
}

func syncDirectory(directory string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	handle, err := os.Open(directory)
	if err != nil {
		return fmt.Errorf("open directory %s: %w", directory, err)
	}
	err = handle.Sync()
	closeErr := handle.Close()
	if err != nil {
		return fmt.Errorf("sync directory %s: %w", directory, err)
	}
	if closeErr != nil {
		return closeErr
	}
	return nil
}
