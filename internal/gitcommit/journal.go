package gitcommit

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	gogitplumbing "github.com/go-git/go-git/v5/plumbing"
	"github.com/gofrs/flock"
	"github.com/oklog/ulid/v2"
)

type JournalStatus string

const (
	JournalPending   JournalStatus = "pending"
	JournalConflict  JournalStatus = "conflict"
	JournalCommitted JournalStatus = "committed"
)

type JournalEntry struct {
	Schema         int                  `json:"schema"`
	OperationID    string               `json:"operation_id"`
	ResourceDigest string               `json:"resource_digest"`
	BaseHead       string               `json:"base_head"`
	Status         JournalStatus        `json:"status"`
	ChangeSet      storage.ChangeSet    `json:"changeset"`
	Request        domain.CommitRequest `json:"request"`
	CommitHash     string               `json:"commit_hash,omitempty"`
	TreeHash       string               `json:"tree_hash,omitempty"`
	Error          string               `json:"error,omitempty"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      time.Time            `json:"updated_at"`
	DeletedAt      *time.Time           `json:"deleted_at,omitempty"`
}

type Journal struct {
	projectRoot string
	directory   string
	now         func() time.Time
}

func NewJournal(projectRoot string) *Journal {
	return &Journal{
		projectRoot: projectRoot,
		directory:   filepath.Join(state.ProjectDirectory(projectRoot), "git-journal"),
		now:         time.Now,
	}
}

func (j *Journal) Directory() string { return j.directory }

func (j *Journal) RecordFailure(changes storage.ChangeSet, request domain.CommitRequest, commitErr error) (JournalEntry, error) {
	digest := ResourceDigest(request.Changes)
	entries, err := j.List()
	if err != nil {
		return JournalEntry{}, err
	}
	for _, entry := range entries {
		if entry.ResourceDigest == digest && entry.Request.Message == request.Message && entry.Status != JournalCommitted && entry.DeletedAt == nil {
			entry.Error = commitErr.Error()
			entry.Status = journalStatus(commitErr)
			entry.UpdatedAt = j.now().UTC()
			return entry, j.Save(entry)
		}
	}
	now := j.now().UTC()
	value, err := ulid.New(ulid.Timestamp(now), rand.Reader)
	if err != nil {
		return JournalEntry{}, err
	}
	request.Changes = sortedCommitChanges(request.Changes)
	entry := JournalEntry{
		Schema: 1, OperationID: "OPR-" + value.String(), ResourceDigest: digest,
		BaseHead: request.ExpectedHead, Status: journalStatus(commitErr), ChangeSet: changes.Clone(), Request: request,
		Error: commitErr.Error(), CreatedAt: now, UpdatedAt: now,
	}
	return entry, j.Save(entry)
}

func (j *Journal) Save(entry JournalEntry) error {
	if !safeOperationID(entry.OperationID) {
		return fmt.Errorf("invalid operation ID %q", entry.OperationID)
	}
	if entry.Schema != 1 || entry.ResourceDigest == "" || entry.ResourceDigest != ResourceDigest(entry.Request.Changes) {
		return errors.New("invalid Git journal entry")
	}
	switch entry.Status {
	case JournalPending, JournalConflict, JournalCommitted:
	default:
		return fmt.Errorf("invalid Git journal status %q", entry.Status)
	}
	if err := os.MkdirAll(j.directory, 0o755); err != nil {
		return err
	}
	lock := flock.New(filepath.Join(j.directory, ".lock"))
	locked, err := lock.TryLock()
	if err != nil || !locked {
		return fmt.Errorf("lock Git journal: %v", err)
	}
	defer lock.Unlock()
	entry.Request.Changes = sortedCommitChanges(entry.Request.Changes)
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = storage.WriteFileAtomic(j.path(entry.OperationID), data, nil)
	return err
}

func (j *Journal) Load(operationID string) (JournalEntry, error) {
	if !safeOperationID(operationID) {
		return JournalEntry{}, fmt.Errorf("invalid operation ID %q", operationID)
	}
	data, err := os.ReadFile(j.path(operationID))
	if err != nil {
		return JournalEntry{}, err
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	var entry JournalEntry
	if err := decoder.Decode(&entry); err != nil {
		return JournalEntry{}, err
	}
	if entry.OperationID != operationID || entry.ResourceDigest != ResourceDigest(entry.Request.Changes) {
		return JournalEntry{}, errors.New("Git journal identity or digest mismatch")
	}
	return entry, nil
}

func (j *Journal) List() ([]JournalEntry, error) {
	items, err := os.ReadDir(j.directory)
	if errors.Is(err, os.ErrNotExist) {
		return []JournalEntry{}, nil
	}
	if err != nil {
		return nil, err
	}
	entries := []JournalEntry{}
	for _, item := range items {
		if item.IsDir() || filepath.Ext(item.Name()) != ".json" {
			continue
		}
		entry, err := j.Load(strings.TrimSuffix(item.Name(), ".json"))
		if err != nil {
			return nil, fmt.Errorf("load Git journal %s: %w", item.Name(), err)
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, k int) bool { return entries[i].OperationID < entries[k].OperationID })
	return entries, nil
}

func (j *Journal) Pending() ([]JournalEntry, error) {
	entries, err := j.List()
	if err != nil {
		return nil, err
	}
	pending := []JournalEntry{}
	for _, entry := range entries {
		if entry.DeletedAt == nil && (entry.Status == JournalPending || entry.Status == JournalConflict) {
			pending = append(pending, entry)
		}
	}
	return pending, nil
}

func (j *Journal) MarkCommitted(operationID string, result domain.CommitResult) (JournalEntry, error) {
	entry, err := j.Load(operationID)
	if err != nil {
		return JournalEntry{}, err
	}
	entry.Status = JournalCommitted
	entry.CommitHash = result.CommitHash
	entry.TreeHash = result.TreeHash
	entry.Error = ""
	entry.UpdatedAt = j.now().UTC()
	return entry, j.Save(entry)
}

func (j *Journal) Retry(ctx context.Context, operationID string, committer domain.Committer) (domain.CommitResult, error) {
	entry, err := j.Load(operationID)
	if err != nil {
		return domain.CommitResult{}, err
	}
	if entry.Status == JournalCommitted {
		return domain.CommitResult{CommitHash: entry.CommitHash, TreeHash: entry.TreeHash, Message: entry.Request.Message}, nil
	}
	if committer == nil {
		return domain.CommitResult{}, errors.New("Git committer is required for journal retry")
	}
	if worktree, err := DiscoverWorktree(j.projectRoot); err == nil {
		if head, headErr := worktree.Repository.Head(); headErr == nil {
			entry.Request.ExpectedHead = head.Hash().String()
		} else if errors.Is(headErr, gogitplumbing.ErrReferenceNotFound) {
			entry.Request.ExpectedHead = ""
		}
	}
	result, err := committer.Commit(ctx, entry.Request)
	if err != nil {
		entry.Status = journalStatus(err)
		entry.Error = err.Error()
		entry.UpdatedAt = j.now().UTC()
		_ = j.Save(entry)
		return domain.CommitResult{}, err
	}
	_, err = j.MarkCommitted(operationID, result)
	return result, err
}

func (j *Journal) RetryPending(ctx context.Context, committer domain.Committer) (map[string]domain.CommitResult, error) {
	entries, err := j.Pending()
	if err != nil {
		return nil, err
	}
	results := map[string]domain.CommitResult{}
	var retryErrors []error
	for _, entry := range entries {
		result, err := j.Retry(ctx, entry.OperationID, committer)
		if err != nil {
			retryErrors = append(retryErrors, fmt.Errorf("%s: %w", entry.OperationID, err))
			continue
		}
		results[entry.OperationID] = result
	}
	return results, errors.Join(retryErrors...)
}

func ResourceDigest(changes []domain.CommitChange) string {
	ordered := sortedCommitChanges(changes)
	data, _ := json.Marshal(ordered)
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func sortedCommitChanges(changes []domain.CommitChange) []domain.CommitChange {
	ordered := make([]domain.CommitChange, len(changes))
	for i, change := range changes {
		ordered[i] = change
		ordered[i].Content = append([]byte(nil), change.Content...)
	}
	sort.Slice(ordered, func(i, k int) bool { return ordered[i].Path < ordered[k].Path })
	return ordered
}

func journalStatus(err error) JournalStatus {
	if errors.Is(err, ErrHeadConflict) {
		return JournalConflict
	}
	return JournalPending
}

func (j *Journal) path(operationID string) string {
	return filepath.Join(j.directory, operationID+".json")
}

func safeOperationID(value string) bool {
	if !strings.HasPrefix(value, "OPR-") {
		return false
	}
	_, err := ulid.Parse(strings.TrimPrefix(value, "OPR-"))
	return err == nil
}
