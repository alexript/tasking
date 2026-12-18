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
	return c.committer.Commit(ctx, request)
}

var _ domain.Committer = (*WorktreeCommitter)(nil)
