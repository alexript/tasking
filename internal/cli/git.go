package cli

import (
	"errors"
	"fmt"

	"github.com/alexript/tasking/internal/config"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/gitcommit"
	"github.com/alexript/tasking/internal/service"
)

func openService(root string, cfg *config.Config) (*service.Service, error) {
	settings, err := cfg.GitAutoCommit()
	if err != nil {
		return nil, err
	}
	if !settings.Enabled {
		return service.Open(root)
	}
	worktree, err := gitcommit.DiscoverWorktree(root)
	if errors.Is(err, gitcommit.ErrNoWorktree) {
		return service.Open(root)
	}
	if err != nil {
		return nil, fmt.Errorf("discover Git worktree: %w", err)
	}
	committer, err := gitcommit.NewWorktreeCommitter(worktree, gitcommit.Options{
		Author:    domain.CommitSignature{Name: settings.Author.Name, Email: settings.Author.Email},
		Committer: domain.CommitSignature{Name: settings.Committer.Name, Email: settings.Committer.Email},
	})
	if err != nil {
		return nil, err
	}
	return service.OpenWithCommitter(root, committer, cfg)
}
