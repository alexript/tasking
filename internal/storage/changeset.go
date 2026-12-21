package storage

import (
	"errors"
	"fmt"
	"sort"

	"github.com/alexript/tasking/internal/domain"
)

type ChangeKind string

const (
	ChangeAdded    ChangeKind = "added"
	ChangeModified ChangeKind = "modified"
	ChangeRemoved  ChangeKind = "removed"
)

type ResourceChange struct {
	Path    string
	Kind    ChangeKind
	Content []byte
	Mode    domain.CommitFileMode
}

type ChangeSet struct {
	Operation        string
	Subject          *ChangeSubject
	Entities         []domain.ID
	Documents        []domain.DocumentID
	RegressionPlans  []domain.RegressionPlanID
	RegressionRuns   []domain.RegressionRunID
	Resources        []string
	Changes          []ResourceChange
}

type ChangeSubject struct {
	Kind     domain.Kind
	ID       string
	Title    string
	EntityID domain.ID
}

func (c *ChangeSet) Add(change ResourceChange) error {
	if change.Path == "" {
		return errors.New("change path is required")
	}
	switch change.Kind {
	case ChangeAdded, ChangeModified, ChangeRemoved:
	default:
		return fmt.Errorf("unknown change kind %q", change.Kind)
	}
	for _, existing := range c.Changes {
		if existing.Path == change.Path {
			return fmt.Errorf("duplicate change path %q", change.Path)
		}
	}
	change.Content = append([]byte(nil), change.Content...)
	c.Changes = append(c.Changes, change)
	return nil
}

func (c ChangeSet) Empty() bool { return len(c.Changes) == 0 }

func (c ChangeSet) CommitChanges() []domain.CommitChange {
	ordered := append([]ResourceChange(nil), c.Changes...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	changes := make([]domain.CommitChange, len(ordered))
	for i, change := range ordered {
		changes[i] = domain.CommitChange{
			Path: change.Path, Content: append([]byte(nil), change.Content...), Mode: change.Mode, Remove: change.Kind == ChangeRemoved,
		}
	}
	return changes
}

func (c ChangeSet) Clone() ChangeSet {
	clone := c
	if c.Subject != nil {
		subject := *c.Subject
		clone.Subject = &subject
	}
	clone.Entities = append([]domain.ID(nil), c.Entities...)
	clone.Documents = append([]domain.DocumentID(nil), c.Documents...)
	clone.RegressionPlans = append([]domain.RegressionPlanID(nil), c.RegressionPlans...)
	clone.RegressionRuns = append([]domain.RegressionRunID(nil), c.RegressionRuns...)
	clone.Resources = append([]string(nil), c.Resources...)
	clone.Changes = make([]ResourceChange, len(c.Changes))
	for i, change := range c.Changes {
		clone.Changes[i] = change
		clone.Changes[i].Content = append([]byte(nil), change.Content...)
	}
	return clone
}
