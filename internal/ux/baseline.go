package ux

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alexript/tasking/internal/storage"
)

type BaselinePaths struct {
	Directory string `json:"directory"`
	JSON      string `json:"json"`
	Markdown  string `json:"markdown"`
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
	directory := filepath.Join(s.projectRoot, ".tasking", "ux", "baselines")
	return BaselinePaths{Directory: directory, JSON: filepath.Join(directory, name+".json"), Markdown: filepath.Join(directory, name+".md")}, nil
}

func (s *BaselineStore) Save(name, reportID string, copySnapshots bool) (BaselinePaths, error) {
	paths, err := s.Paths(name)
	if err != nil {
		return BaselinePaths{}, err
	}
	report, err := NewStore(s.projectRoot).Load(reportID)
	if err != nil {
		return BaselinePaths{}, err
	}
	report = report.Canonical()
	if !copySnapshots {
		report = withoutSnapshots(report)
	}
	baseline := Baseline{Name: name, SourceReportID: reportID, Report: report}
	data, err := json.MarshalIndent(baseline, "", "  ")
	if err != nil {
		return BaselinePaths{}, err
	}
	data = append(data, '\n')
	if _, err := storage.WriteFileAtomic(paths.JSON, data, nil); err != nil {
		return BaselinePaths{}, err
	}
	if _, err := storage.WriteFileAtomic(paths.Markdown, renderReportMarkdown(report), nil); err != nil {
		return BaselinePaths{}, err
	}
	return paths, nil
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
