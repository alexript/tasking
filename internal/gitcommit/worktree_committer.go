package gitcommit

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexript/tasking/internal/domain"
)

type WorktreeCommitter struct {
	worktree  *Worktree
	committer *Committer
}

func NewWorktreeCommitter(worktree *Worktree, options Options) (*WorktreeCommitter, error) {
	if worktree == nil {
		return nil, errors.New("Git worktree is required")
	}
	committer, err := NewWithOptions(worktree.Repository, options)
	if err != nil {
		return nil, err
	}
	return &WorktreeCommitter{worktree: worktree, committer: committer}, nil
}

func (c *WorktreeCommitter) Commit(ctx context.Context, request domain.CommitRequest) (domain.CommitResult, error) {
	changes := make([]domain.CommitChange, 0, len(request.Changes))
	for _, change := range request.Changes {
		result := c.worktree.ResolveResourcePath(change.Path)
		switch result.Status {
		case PathResolved:
			change.Path = result.Path
			changes = append(changes, change)
		case PathSkipped:
			continue
		case PathConflict:
			return domain.CommitResult{}, fmt.Errorf("%w: %s: %s", ErrResourcePath, result.Resource, result.Reason)
		default:
			return domain.CommitResult{}, fmt.Errorf("%w: %s", ErrResourcePath, result.Resource)
		}
	}
	if len(changes) == 0 {
		return domain.CommitResult{Message: request.Message}, nil
	}
	request.Changes = changes
	if err := ctx.Err(); err != nil {
		return domain.CommitResult{}, err
	}
	if err := validateRequest(request); err != nil {
		return domain.CommitResult{}, err
	}
	unlock, err := c.committer.lock(ctx)
	if err != nil {
		return domain.CommitResult{}, err
	}
	defer unlock()
	indexPath, err := c.gitIndexPath()
	if err != nil {
		return domain.CommitResult{}, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	releaseIndex, err := acquireGitIndexLock(indexPath)
	if err != nil {
		return domain.CommitResult{}, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	defer func() { _ = releaseIndex() }()
	if err := validateGitIndexForUpdate(indexPath); err != nil {
		return domain.CommitResult{}, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	base, err := captureIndexBase(c.worktree.Repository, request.Changes)
	if err != nil {
		return domain.CommitResult{}, err
	}
	result, err := c.committer.commitLocked(request)
	if err != nil {
		return result, err
	}
	if err := c.synchronizeCommittedIndex(result.CommitHash, request.Changes, base); err != nil {
		return result, err
	}
	if !result.Created {
		synchronized, err := c.requestedIndexSynchronized(result.CommitHash, request.Changes)
		if err != nil {
			return result, err
		}
		if !synchronized {
			return result, fmt.Errorf("%w: index entries differ from the no-op commit", ErrIndexUpdate)
		}
	}
	if err := releaseIndex(); err != nil {
		return result, fmt.Errorf("%w: %w", ErrIndexUpdate, err)
	}
	return result, nil
}

var _ domain.Committer = (*WorktreeCommitter)(nil)
