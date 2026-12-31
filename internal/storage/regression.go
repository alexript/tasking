package storage

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"gopkg.in/yaml.v3"
)

const RegressionSchemaVersion = 1

type regressionCaseFrontMatter struct {
	ID            domain.RegressionCaseID `yaml:"id"`
	Title         string                  `yaml:"title"`
	Preconditions string                  `yaml:"preconditions,omitempty"`
	Steps         []string                `yaml:"steps"`
	Expected      string                  `yaml:"expected"`
	Priority      int64                   `yaml:"priority"`
	Enabled       bool                    `yaml:"enabled"`
}

type regressionPlanFrontMatter struct {
	Schema    int                         `yaml:"schema"`
	ID        domain.RegressionPlanID     `yaml:"id"`
	EntityID  domain.ID                   `yaml:"entity_id"`
	Title     string                      `yaml:"title"`
	Cases     []regressionCaseFrontMatter `yaml:"cases"`
	CreatedAt time.Time                   `yaml:"created_at"`
	UpdatedAt time.Time                   `yaml:"updated_at"`
	DeletedAt *time.Time                  `yaml:"deleted_at"`
}

type regressionResultFrontMatter struct {
	CaseID domain.RegressionCaseID    `yaml:"case_id"`
	Status domain.RegressionRunStatus `yaml:"status"`
	Note   string                     `yaml:"note,omitempty"`
}

type regressionRunFrontMatter struct {
	Schema     int                           `yaml:"schema"`
	ID         domain.RegressionRunID        `yaml:"id"`
	PlanID     domain.RegressionPlanID       `yaml:"plan_id"`
	EntityID   domain.ID                     `yaml:"entity_id"`
	PlanDigest string                        `yaml:"plan_digest"`
	Results    []regressionResultFrontMatter `yaml:"results"`
	StartedAt  time.Time                     `yaml:"started_at"`
	FinishedAt time.Time                     `yaml:"finished_at"`
	CreatedAt  time.Time                     `yaml:"created_at"`
}

func RegressionPlanPath(projectRoot string, id domain.RegressionPlanID) string {
	return filepath.Join(projectRoot, ProjectDirName, RegressionsDirName, PlansDirName, string(id)+".md")
}

func RegressionRunPath(projectRoot string, id domain.RegressionRunID) string {
	return filepath.Join(projectRoot, ProjectDirName, RegressionsDirName, RunsDirName, string(id)+".md")
}

func MarshalRegressionPlan(plan *domain.RegressionPlan) ([]byte, error) {
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	cases := make([]regressionCaseFrontMatter, len(plan.Cases))
	for index, item := range plan.Cases {
		cases[index] = regressionCaseFrontMatter{
			ID: item.ID, Title: item.Title, Preconditions: item.Preconditions,
			Steps: append([]string(nil), item.Steps...), Expected: item.Expected,
			Priority: item.Priority, Enabled: item.Enabled,
		}
	}
	metadata := regressionPlanFrontMatter{
		Schema: RegressionSchemaVersion, ID: plan.ID, EntityID: plan.EntityID,
		Title: plan.Title, Cases: cases,
		CreatedAt: plan.CreatedAt.UTC(), UpdatedAt: plan.UpdatedAt.UTC(), DeletedAt: utcTimePointer(plan.DeletedAt),
	}
	return marshalRegressionDocument(metadata, plan.Description)
}

func ParseRegressionPlan(data []byte) (*domain.RegressionPlan, error) {
	metadataData, body, err := splitRegressionFrontMatter(data)
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(strings.NewReader(metadataData))
	decoder.KnownFields(true)
	var metadata regressionPlanFrontMatter
	if err := decoder.Decode(&metadata); err != nil {
		return nil, fmt.Errorf("%w: decode regression plan front matter: %v", domain.ErrInvalidRegressionPlan, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%w: regression plan front matter must contain one YAML document", domain.ErrInvalidRegressionPlan)
	}
	if metadata.Schema != RegressionSchemaVersion {
		return nil, fmt.Errorf("%w: unsupported regression plan schema %d", domain.ErrInvalidRegressionPlan, metadata.Schema)
	}
	if metadata.CreatedAt.IsZero() || metadata.UpdatedAt.IsZero() {
		return nil, fmt.Errorf("%w: regression plan created_at and updated_at are required", domain.ErrInvalidRegressionPlan)
	}
	plan := &domain.RegressionPlan{
		ID: metadata.ID, EntityID: metadata.EntityID, Title: metadata.Title,
		Description: body,
		CreatedAt:   metadata.CreatedAt.UTC(), UpdatedAt: metadata.UpdatedAt.UTC(), DeletedAt: utcTimePointer(metadata.DeletedAt),
	}
	plan.Cases = make([]domain.RegressionCase, len(metadata.Cases))
	for index, item := range metadata.Cases {
		plan.Cases[index] = domain.RegressionCase{
			ID: item.ID, Title: item.Title, Preconditions: item.Preconditions,
			Steps: append([]string(nil), item.Steps...), Expected: item.Expected,
			Priority: item.Priority, Enabled: item.Enabled,
		}
	}
	if err := plan.Validate(); err != nil {
		return nil, err
	}
	return plan, nil
}

func MarshalRegressionRun(run *domain.RegressionRun) ([]byte, error) {
	if err := run.Validate(); err != nil {
		return nil, err
	}
	results := make([]regressionResultFrontMatter, len(run.Results))
	for index, result := range run.Results {
		results[index] = regressionResultFrontMatter{CaseID: result.CaseID, Status: result.Status, Note: result.Note}
	}
	metadata := regressionRunFrontMatter{
		Schema: RegressionSchemaVersion, ID: run.ID, PlanID: run.PlanID, EntityID: run.EntityID,
		PlanDigest: run.PlanDigest, Results: results,
		StartedAt: run.StartedAt.UTC(), FinishedAt: run.FinishedAt.UTC(), CreatedAt: run.CreatedAt.UTC(),
	}
	return marshalRegressionDocument(metadata, run.Summary)
}

func ParseRegressionRun(data []byte) (*domain.RegressionRun, error) {
	metadataData, body, err := splitRegressionFrontMatter(data)
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(strings.NewReader(metadataData))
	decoder.KnownFields(true)
	var metadata regressionRunFrontMatter
	if err := decoder.Decode(&metadata); err != nil {
		return nil, fmt.Errorf("%w: decode regression run front matter: %v", domain.ErrInvalidRegressionPlan, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%w: regression run front matter must contain one YAML document", domain.ErrInvalidRegressionPlan)
	}
	if metadata.Schema != RegressionSchemaVersion {
		return nil, fmt.Errorf("%w: unsupported regression run schema %d", domain.ErrInvalidRegressionPlan, metadata.Schema)
	}
	if metadata.CreatedAt.IsZero() {
		return nil, fmt.Errorf("%w: regression run created_at is required", domain.ErrInvalidRegressionPlan)
	}
	run := &domain.RegressionRun{
		ID: metadata.ID, PlanID: metadata.PlanID, EntityID: metadata.EntityID,
		PlanDigest: metadata.PlanDigest, Summary: body,
		StartedAt: metadata.StartedAt.UTC(), FinishedAt: metadata.FinishedAt.UTC(), CreatedAt: metadata.CreatedAt.UTC(),
	}
	if run.StartedAt.IsZero() {
		run.StartedAt = run.CreatedAt
	}
	if run.FinishedAt.IsZero() {
		run.FinishedAt = run.StartedAt
	}
	run.Results = make([]domain.RegressionCaseResult, len(metadata.Results))
	for index, result := range metadata.Results {
		run.Results[index] = domain.RegressionCaseResult{CaseID: result.CaseID, Status: result.Status, Note: result.Note}
	}
	if err := run.Validate(); err != nil {
		return nil, err
	}
	return run, nil
}

func marshalRegressionDocument(metadata any, body string) ([]byte, error) {
	data, err := yaml.Marshal(metadata)
	if err != nil {
		return nil, err
	}
	var output bytes.Buffer
	output.WriteString("---\n")
	output.Write(data)
	output.WriteString("---\n")
	content := NormalizeBodyText(body)
	if content != "" {
		output.WriteByte('\n')
		output.WriteString(content)
		output.WriteByte('\n')
	}
	return output.Bytes(), nil
}

func splitRegressionFrontMatter(data []byte) (string, string, error) {
	normalized := normalizeNewlines(string(data))
	if !strings.HasPrefix(normalized, "---\n") {
		return "", "", fmt.Errorf("%w: regression document must start with YAML front matter", domain.ErrInvalidRegressionPlan)
	}
	remainder := strings.TrimPrefix(normalized, "---\n")
	separator := strings.Index(remainder, "\n---\n")
	bodyStart := 5
	if separator < 0 {
		separator = strings.Index(remainder, "\n---")
		bodyStart = 4
		if separator < 0 || separator+bodyStart != len(remainder) {
			return "", "", fmt.Errorf("%w: regression document front matter is not terminated", domain.ErrInvalidRegressionPlan)
		}
	}
	metadataData := remainder[:separator]
	body := strings.TrimPrefix(remainder[separator+bodyStart:], "\n")
	body = strings.TrimRight(body, "\n")
	return metadataData, body, nil
}

func ReadRegressionPlanFile(path string) (*domain.RegressionPlan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read regression plan %s: %w", path, err)
	}
	return ParseRegressionPlan(data)
}

func ReadRegressionRunFile(path string) (*domain.RegressionRun, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read regression run %s: %w", path, err)
	}
	return ParseRegressionRun(data)
}

func readRegressionPlanFileVersion(path string) (*domain.RegressionPlan, Version, error) {
	version, data, err := ReadResourceFile(path)
	if err != nil {
		return nil, Version{}, fmt.Errorf("read regression plan %s: %w", path, err)
	}
	if !version.Exists {
		return nil, Version{}, fmt.Errorf("read regression plan %s: %w", path, os.ErrNotExist)
	}
	plan, err := ParseRegressionPlan(data)
	if err != nil {
		return nil, Version{}, err
	}
	return plan, version, nil
}

func readRegressionRunFileVersion(path string) (*domain.RegressionRun, Version, error) {
	version, data, err := ReadResourceFile(path)
	if err != nil {
		return nil, Version{}, fmt.Errorf("read regression run %s: %w", path, err)
	}
	if !version.Exists {
		return nil, Version{}, fmt.Errorf("read regression run %s: %w", path, os.ErrNotExist)
	}
	run, err := ParseRegressionRun(data)
	if err != nil {
		return nil, Version{}, err
	}
	return run, version, nil
}

func WriteRegressionPlanAtomic(projectRoot string, plan *domain.RegressionPlan, expected *Version) (bool, error) {
	_, written, err := WriteRegressionPlanResourceAtomic(projectRoot, plan, expected)
	return written, err
}

func WriteRegressionPlanResourceAtomic(projectRoot string, plan *domain.RegressionPlan, expected *Version) (ResourceChange, bool, error) {
	data, err := MarshalRegressionPlan(plan)
	if err != nil {
		return ResourceChange{}, false, err
	}
	return WriteResourceAtomic(projectRoot, RegressionPlanPath(projectRoot, plan.ID), data, expected)
}

func WriteRegressionRunAtomic(projectRoot string, run *domain.RegressionRun, expected *Version) (bool, error) {
	_, written, err := WriteRegressionRunResourceAtomic(projectRoot, run, expected)
	return written, err
}

func WriteRegressionRunResourceAtomic(projectRoot string, run *domain.RegressionRun, expected *Version) (ResourceChange, bool, error) {
	data, err := MarshalRegressionRun(run)
	if err != nil {
		return ResourceChange{}, false, err
	}
	return WriteResourceAtomic(projectRoot, RegressionRunPath(projectRoot, run.ID), data, expected)
}

func (p *Project) loadRegressionPlans() ([]Issue, error) {
	directory := filepath.Join(p.Root, ProjectDirName, RegressionsDirName, PlansDirName)
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read regression plans: %w", err)
	}
	var issues []Issue
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		plan, version, err := readRegressionPlanFileVersion(path)
		if err != nil {
			issues = append(issues, Issue{Code: "parse", Path: path, Message: err.Error()})
			continue
		}
		if expected := string(plan.ID) + ".md"; entry.Name() != expected {
			issues = append(issues, Issue{Code: "invalid_filename", Path: path, EntityID: string(plan.EntityID), Message: fmt.Sprintf("regression plan ID %s requires filename %s", plan.ID, expected)})
			continue
		}
		if _, exists := p.Plans[plan.ID]; exists {
			issues = append(issues, Issue{Code: "duplicate_id", Path: path, EntityID: string(plan.EntityID), Message: fmt.Sprintf("duplicate regression plan ID %s", plan.ID)})
			continue
		}
		p.Plans[plan.ID] = plan
		p.PlanVersions[plan.ID] = version
	}
	return issues, nil
}

func (p *Project) loadRegressionRuns() ([]Issue, error) {
	directory := filepath.Join(p.Root, ProjectDirName, RegressionsDirName, RunsDirName)
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read regression runs: %w", err)
	}
	var issues []Issue
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		run, version, err := readRegressionRunFileVersion(path)
		if err != nil {
			issues = append(issues, Issue{Code: "parse", Path: path, Message: err.Error()})
			continue
		}
		if expected := string(run.ID) + ".md"; entry.Name() != expected {
			issues = append(issues, Issue{Code: "invalid_filename", Path: path, EntityID: string(run.EntityID), Message: fmt.Sprintf("regression run ID %s requires filename %s", run.ID, expected)})
			continue
		}
		if _, exists := p.Runs[run.ID]; exists {
			issues = append(issues, Issue{Code: "duplicate_id", Path: path, EntityID: string(run.EntityID), Message: fmt.Sprintf("duplicate regression run ID %s", run.ID)})
			continue
		}
		p.Runs[run.ID] = run
		p.RunVersions[run.ID] = version
	}
	return issues, nil
}

func (p *Project) RebuildRegressionIndexes() {
	p.buildRegressionIndexes()
}

func (p *Project) buildRegressionIndexes() {
	p.PlansByEntity = map[domain.ID][]domain.RegressionPlanID{}
	for id, plan := range p.Plans {
		p.PlansByEntity[plan.EntityID] = append(p.PlansByEntity[plan.EntityID], id)
	}
	for entityID := range p.PlansByEntity {
		ids := p.PlansByEntity[entityID]
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	}
	p.RunsByPlan = map[domain.RegressionPlanID][]domain.RegressionRunID{}
	for id, run := range p.Runs {
		p.RunsByPlan[run.PlanID] = append(p.RunsByPlan[run.PlanID], id)
	}
	for planID := range p.RunsByPlan {
		ids := p.RunsByPlan[planID]
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	}
}
