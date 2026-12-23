package ux

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"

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
	report = report.Canonical()
	if !copySnapshots {
		report = withoutSnapshots(report)
	}
	baseline := Baseline{Name: name, SourceReportID: reportID, Report: report}
	data, err := json.MarshalIndent(baseline, "", "  ")
	if err != nil {
		return BaselinePaths{}, storage.ChangeSet{}, err
	}
	data = append(data, '\n')
	changes := storage.ChangeSet{
		Operation: "ux.save_baseline",
		Subject:   &storage.ChangeSubject{Kind: "ux_baseline", ID: name, Title: reportID},
		Resources: []string{reportID},
	}
	writes := []storage.ManagedResourceWrite{
		{Path: paths.JSON, Content: data},
		{Path: paths.Markdown, Content: renderReportMarkdown(report)},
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

// Exists reports whether a baseline with the stable name has saved files.
func (s *BaselineStore) Exists(name string) bool {
	paths, err := s.Paths(name)
	if err != nil {
		return false
	}
	_, err = os.Stat(paths.JSON)
	return err == nil
}

func withoutSnapshots(report Report) Report {
	report.InitialSnapshot = nil
	report.FinalSnapshot = nil
	for index := range report.Steps {
		report.Steps[index].Before = nil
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
