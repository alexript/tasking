package ux

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/alexript/tasking/internal/storage"
)

// BaselineDirectory is the managed project directory holding baseline files.
const BaselineDirectory = ".tasking/ux/baselines"

type BaselinePaths struct {
	Directory string `json:"directory"`
	JSON      string `json:"json"`
	Markdown  string `json:"markdown"`
}

// BaselineResourcePath returns the managed project-relative path of a
// baseline file with the given extension, validating the stable name.
func BaselineResourcePath(name, extension string) (string, error) {
	if !safePathComponent(name) {
		return "", fmt.Errorf("invalid baseline name %q", name)
	}
	return path.Join(BaselineDirectory, name+extension), nil
}

type Baseline struct {
	Name           string `json:"name"`
	SourceReportID string `json:"source_report_id"`
	Report         Report `json:"report"`
}

type BaselineStore struct {
	projectRoot string
}

func NewBaselineStore(projectRoot string) *BaselineStore {
	return &BaselineStore{projectRoot: projectRoot}
}

func (s *BaselineStore) Paths(name string) (BaselinePaths, error) {
	if !safePathComponent(name) {
		return BaselinePaths{}, fmt.Errorf("invalid baseline name %q", name)
	}
	directory := filepath.Join(s.projectRoot, filepath.FromSlash(BaselineDirectory))
	return BaselinePaths{Directory: directory, JSON: filepath.Join(directory, name+".json"), Markdown: filepath.Join(directory, name+".md")}, nil
}

func (s *BaselineStore) Save(name, reportID string, copySnapshots bool) (BaselinePaths, error) {
	paths, _, err := s.SaveResource(name, reportID, copySnapshots)
	return paths, err
}

func (s *BaselineStore) SaveResource(name, reportID string, copySnapshots bool) (BaselinePaths, storage.ChangeSet, error) {
	paths, err := s.Paths(name)
	if err != nil {
		return BaselinePaths{}, storage.ChangeSet{}, err
	}
	report, err := NewStore(s.projectRoot).Load(reportID)
	if err != nil {
		return BaselinePaths{}, storage.ChangeSet{}, err
	}
	_, artifacts, err := s.Build(name, report, copySnapshots)
	if err != nil {
		return BaselinePaths{}, storage.ChangeSet{}, err
	}
	changes := storage.ChangeSet{
		Operation: "ux.save_baseline",
		Subject:   &storage.ChangeSubject{Kind: "ux_baseline", ID: name, Title: reportID},
		Resources: []string{reportID},
	}
	writes := []storage.ManagedResourceWrite{
		{Path: paths.JSON, Content: artifacts.JSON},
		{Path: paths.Markdown, Content: artifacts.Markdown},
	}
	written, err := storage.WriteManagedResourceBatch(s.projectRoot, writes)
	if err != nil {
		return BaselinePaths{}, storage.ChangeSet{}, err
	}
	for _, resource := range written {
		if err := changes.Add(resource); err != nil {
			return BaselinePaths{}, storage.ChangeSet{}, err
		}
	}
	return paths, changes, nil
}

// BaselineArtifacts holds the deterministic JSON and Markdown bytes of a
// baseline built from a report.
type BaselineArtifacts struct {
	JSON     []byte
	Markdown []byte
}

// Build assembles the baseline and its deterministic JSON and Markdown bytes
// from a report without touching the filesystem, so callers can preview the
// resulting content or compare it against the stored files.
func (s *BaselineStore) Build(name string, report Report, copySnapshots bool) (Baseline, BaselineArtifacts, error) {
	if _, err := s.Paths(name); err != nil {
		return Baseline{}, BaselineArtifacts{}, err
	}
	report = report.Canonical()
	if !copySnapshots {
		report = forBaselineStorage(report)
	}
	baseline := Baseline{Name: name, SourceReportID: report.ID, Report: report}
	data, err := json.MarshalIndent(baseline, "", "  ")
	if err != nil {
		return Baseline{}, BaselineArtifacts{}, err
	}
	return baseline, BaselineArtifacts{JSON: append(data, '\n'), Markdown: renderReportMarkdown(report)}, nil
}

// UpdateResource rewrites an existing baseline from a new report. The write
// is skipped when the built artifacts match the stored files byte for byte,
// and otherwise the stored files are protected with their current versions so
// a concurrent change fails instead of being overwritten silently.
func (s *BaselineStore) UpdateResource(name, reportID string, copySnapshots bool) (BaselinePaths, Baseline, bool, storage.ChangeSet, error) {
	paths, err := s.Paths(name)
	if err != nil {
		return BaselinePaths{}, Baseline{}, false, storage.ChangeSet{}, err
	}
	currentJSON, err := os.ReadFile(paths.JSON)
	if err != nil {
		return BaselinePaths{}, Baseline{}, false, storage.ChangeSet{}, fmt.Errorf("read baseline %s: %w", name, err)
	}
	currentMarkdown, err := os.ReadFile(paths.Markdown)
	if err != nil {
		return BaselinePaths{}, Baseline{}, false, storage.ChangeSet{}, fmt.Errorf("read baseline %s: %w", name, err)
	}
	report, err := NewStore(s.projectRoot).Load(reportID)
	if err != nil {
		return BaselinePaths{}, Baseline{}, false, storage.ChangeSet{}, err
	}
	baseline, artifacts, err := s.Build(name, report, copySnapshots)
	if err != nil {
		return BaselinePaths{}, Baseline{}, false, storage.ChangeSet{}, err
	}
	if bytes.Equal(currentJSON, artifacts.JSON) && bytes.Equal(currentMarkdown, artifacts.Markdown) {
		return paths, baseline, false, storage.ChangeSet{}, nil
	}
	jsonVersion, err := storage.FileVersion(paths.JSON)
	if err != nil {
		return BaselinePaths{}, Baseline{}, false, storage.ChangeSet{}, fmt.Errorf("read baseline %s: %w", name, err)
	}
	markdownVersion, err := storage.FileVersion(paths.Markdown)
	if err != nil {
		return BaselinePaths{}, Baseline{}, false, storage.ChangeSet{}, fmt.Errorf("read baseline %s: %w", name, err)
	}
	changes := storage.ChangeSet{
		Operation: "ux.update_baseline",
		Subject:   &storage.ChangeSubject{Kind: "ux_baseline", ID: name, Title: reportID},
		Resources: []string{reportID},
	}
	writes := []storage.ManagedResourceWrite{
		{Path: paths.JSON, Content: artifacts.JSON, ExpectedVersion: &jsonVersion},
		{Path: paths.Markdown, Content: artifacts.Markdown, ExpectedVersion: &markdownVersion},
	}
	written, err := storage.WriteManagedResourceBatch(s.projectRoot, writes)
	if err != nil {
		return BaselinePaths{}, Baseline{}, false, storage.ChangeSet{}, err
	}
	for _, resource := range written {
		if err := changes.Add(resource); err != nil {
			return BaselinePaths{}, Baseline{}, false, storage.ChangeSet{}, err
		}
	}
	return paths, baseline, true, changes, nil
}

func (s *BaselineStore) Load(name string) (Baseline, error) {
	paths, err := s.Paths(name)
	if err != nil {
		return Baseline{}, err
	}
	data, err := os.ReadFile(paths.JSON)
	if err != nil {
		return Baseline{}, err
	}
	var baseline Baseline
	if err := decodeStrictJSON(data, &baseline); err != nil {
		return Baseline{}, fmt.Errorf("decode baseline %s: %w", name, err)
	}
	if baseline.Name != name || baseline.SourceReportID != baseline.Report.ID {
		return Baseline{}, fmt.Errorf("baseline %s metadata is inconsistent", name)
	}
	return baseline, nil
}

// LoadReport resolves a baseline by its stable name or source report ID. The
// boolean result reports whether a matching versioned baseline was found.
func (s *BaselineStore) LoadReport(reference string) (Report, bool, error) {
	if _, err := s.Paths(reference); err != nil {
		return Report{}, false, err
	}
	baseline, err := s.Load(reference)
	if err == nil {
		if err := baseline.Report.ValidateForReplay(); err != nil {
			return Report{}, false, fmt.Errorf("validate baseline %s report: %w", reference, err)
		}
		return baseline.Report, true, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return Report{}, false, err
	}
	directory := filepath.Join(s.projectRoot, filepath.FromSlash(BaselineDirectory))
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return Report{}, false, nil
	}
	if err != nil {
		return Report{}, false, err
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".json")
		baseline, err := s.Load(name)
		if err != nil {
			return Report{}, false, err
		}
		if baseline.SourceReportID != reference {
			continue
		}
		if err := baseline.Report.ValidateForReplay(); err != nil {
			return Report{}, false, fmt.Errorf("validate baseline %s report: %w", name, err)
		}
		return baseline.Report, true, nil
	}
	return Report{}, false, nil
}

// Exists reports whether a baseline with the stable name has saved files.
func (s *BaselineStore) Exists(name string) bool {
	paths, err := s.Paths(name)
	if err != nil {
		return false
	}
	_, err = os.Stat(paths.JSON)
	return err == nil
}

// forBaselineStorage keeps the snapshot data a later replay needs and strips
// the rest: the initial snapshot carries the recorded terminal size and each
// step's pre-action snapshot rebinds recorded coordinate clicks, while the
// final snapshot and the per-step post-action snapshots are re-created live
// when the actions run again.
func forBaselineStorage(report Report) Report {
	report.FinalSnapshot = nil
	for index := range report.Steps {
		report.Steps[index].After = nil
		for changeIndex := range report.Steps[index].StateChanges {
			change := &report.Steps[index].StateChanges[changeIndex]
			if change.Path == "text" {
				change.Before = digestBytes([]byte(change.Before))
				change.After = digestBytes([]byte(change.After))
			}
		}
	}
	return report
}
