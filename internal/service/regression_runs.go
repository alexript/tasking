package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/storage"
)

type RecordRegressionRunInput struct {
	ExpectedVersion *storage.Version
	StartedAt       time.Time
	FinishedAt      time.Time
	Results         []domain.RegressionCaseResult
	Summary         string
}

type RegressionRunCounts struct {
	Pass    int `json:"pass"`
	Fail    int `json:"fail"`
	Blocked int `json:"blocked"`
	Skipped int `json:"skipped"`
	NotRun  int `json:"not_run"`
}

type RecordedRegressionRun struct {
	Run           *domain.RegressionRun      `json:"run"`
	Counts        RegressionRunCounts        `json:"counts"`
	OverallStatus domain.RegressionRunStatus `json:"overall_status"`
}

func (s *Service) RecordRegressionRun(ctx context.Context, planID domain.RegressionPlanID, input RecordRegressionRunInput) (RecordedRegressionRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return RecordedRegressionRun{}, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return RecordedRegressionRun{}, err
	}
	plan := s.project.Plans[planID]
	if plan == nil {
		return RecordedRegressionRun{}, fmt.Errorf("%w: %s", domain.ErrEntityNotFound, planID)
	}
	if plan.DeletedAt != nil {
		return RecordedRegressionRun{}, fmt.Errorf("%w: regression plan %s is deleted", domain.ErrInvalidRegressionPlan, planID)
	}
	version := s.project.PlanVersions[planID]
	if input.ExpectedVersion != nil && *input.ExpectedVersion != version {
		return RecordedRegressionRun{}, storage.ErrVersionConflict
	}
	results, err := normalizeRegressionResults(plan, input.Results)
	if err != nil {
		return RecordedRegressionRun{}, err
	}
	digest, err := regressionPlanDigest(plan)
	if err != nil {
		return RecordedRegressionRun{}, err
	}
	now := s.now().UTC()
	run, err := domain.NewRegressionRun(plan.ID, plan.EntityID, digest, results, storage.NormalizeBodyText(input.Summary), now)
	if err != nil {
		return RecordedRegressionRun{}, err
	}
	run.StartedAt = input.StartedAt.UTC()
	if run.StartedAt.IsZero() {
		run.StartedAt = now
	}
	run.FinishedAt = input.FinishedAt.UTC()
	if run.FinishedAt.IsZero() {
		run.FinishedAt = run.StartedAt
	}
	if err := run.Validate(); err != nil {
		return RecordedRegressionRun{}, err
	}
	resource, _, err := storage.WriteRegressionRunResourceAtomic(s.root, run, &storage.Version{})
	if err != nil {
		return RecordedRegressionRun{}, err
	}
	changes := storage.ChangeSet{
		Operation:       "regression_run_record",
		Subject:         regressionRunChangeSubject(s.project.Entities, plan, run),
		RegressionPlans: []domain.RegressionPlanID{planID},
		RegressionRuns:  []domain.RegressionRunID{run.ID},
	}
	if err := changes.Add(resource); err != nil {
		return RecordedRegressionRun{}, err
	}
	stored, err := s.storeRegressionRun(run.ID)
	if err != nil {
		return RecordedRegressionRun{}, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return recordedRegressionRun(stored), err
	}
	return recordedRegressionRun(stored), nil
}

func (s *Service) ListRegressionRuns(planID domain.RegressionPlanID) []*domain.RegressionRun {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := append([]domain.RegressionRunID(nil), s.project.RunsByPlan[planID]...)
	runs := make([]*domain.RegressionRun, 0, len(ids))
	for _, id := range ids {
		if run := s.project.Runs[id]; run != nil {
			runs = append(runs, run.Clone())
		}
	}
	sort.Slice(runs, func(i, j int) bool {
		if !runs[i].CreatedAt.Equal(runs[j].CreatedAt) {
			return runs[i].CreatedAt.Before(runs[j].CreatedAt)
		}
		return runs[i].ID < runs[j].ID
	})
	return runs
}

func (s *Service) LatestRegressionRun(planID domain.RegressionPlanID) (*domain.RegressionRun, bool) {
	runs := s.ListRegressionRuns(planID)
	if len(runs) == 0 {
		return nil, false
	}
	return runs[len(runs)-1], true
}

func SummarizeRegressionRun(run *domain.RegressionRun) (RegressionRunCounts, domain.RegressionRunStatus) {
	counts := RegressionRunCounts{}
	if run != nil {
		for _, result := range run.Results {
			switch result.Status {
			case domain.RunStatusPass:
				counts.Pass++
			case domain.RunStatusFail:
				counts.Fail++
			case domain.RunStatusBlocked:
				counts.Blocked++
			case domain.RunStatusSkipped:
				counts.Skipped++
			case domain.RunStatusNotRun:
				counts.NotRun++
			}
		}
	}
	status := domain.RunStatusSkipped
	switch {
	case counts.Fail > 0:
		status = domain.RunStatusFail
	case counts.Blocked > 0:
		status = domain.RunStatusBlocked
	case counts.NotRun > 0:
		status = domain.RunStatusNotRun
	case counts.Pass > 0:
		status = domain.RunStatusPass
	case counts.Skipped > 0:
		status = domain.RunStatusSkipped
	}
	return counts, status
}

func normalizeRegressionResults(plan *domain.RegressionPlan, results []domain.RegressionCaseResult) ([]domain.RegressionCaseResult, error) {
	provided := map[domain.RegressionCaseID]domain.RegressionCaseResult{}
	for _, result := range results {
		if _, duplicate := provided[result.CaseID]; duplicate {
			return nil, fmt.Errorf("%w: duplicate result for case %s", domain.ErrInvalidRegressionPlan, result.CaseID)
		}
		if _, ok := plan.Case(result.CaseID); !ok {
			return nil, fmt.Errorf("%w: %s", domain.ErrRegressionCaseUnknown, result.CaseID)
		}
		if !result.Status.Valid() {
			return nil, fmt.Errorf("%w: invalid status %s for case %s", domain.ErrInvalidRegressionPlan, result.Status, result.CaseID)
		}
		provided[result.CaseID] = result
	}
	normalized := make([]domain.RegressionCaseResult, 0, len(plan.Cases))
	for _, item := range plan.Cases {
		result, ok := provided[item.ID]
		if !ok {
			if item.Enabled {
				return nil, fmt.Errorf("%w: missing result for enabled case %s", domain.ErrInvalidRegressionPlan, item.ID)
			}
			result = domain.RegressionCaseResult{CaseID: item.ID, Status: domain.RunStatusSkipped}
		}
		if !item.Enabled && result.Status != domain.RunStatusSkipped && result.Status != domain.RunStatusNotRun {
			return nil, fmt.Errorf("%w: disabled case %s requires skipped or not_run", domain.ErrInvalidRegressionPlan, item.ID)
		}
		normalized = append(normalized, result)
	}
	return normalized, nil
}

func regressionPlanDigest(plan *domain.RegressionPlan) (string, error) {
	data, err := storage.MarshalRegressionPlan(plan)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

func recordedRegressionRun(run *domain.RegressionRun) RecordedRegressionRun {
	counts, status := SummarizeRegressionRun(run)
	return RecordedRegressionRun{Run: run.Clone(), Counts: counts, OverallStatus: status}
}

func (s *Service) storeRegressionRun(id domain.RegressionRunID) (*domain.RegressionRun, error) {
	path := storage.RegressionRunPath(s.root, id)
	run, err := storage.ReadRegressionRunFile(path)
	if err != nil {
		return nil, err
	}
	version, err := storage.FileVersion(path)
	if err != nil {
		return nil, err
	}
	s.project.Runs[id] = run
	s.project.RunVersions[id] = version
	s.project.RebuildRegressionIndexes()
	return run, nil
}

func regressionRunChangeSubject(entities map[domain.ID]*domain.Entity, plan *domain.RegressionPlan, run *domain.RegressionRun) *storage.ChangeSubject {
	subject := regressionChangeSubject(entities, plan)
	subject.ID = string(run.ID)
	return subject
}
