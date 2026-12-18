package gitcommit

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	gogitconfig "github.com/go-git/go-git/v5/config"
)

func (c *Committer) signatures(request domain.CommitRequest) (domain.CommitSignature, domain.CommitSignature, error) {
	config, err := c.repository.ConfigScoped(gogitconfig.SystemScope)
	if err != nil {
		return domain.CommitSignature{}, domain.CommitSignature{}, fmt.Errorf("read Git author config: %w", err)
	}
	author := domain.CommitSignature{Name: config.User.Name, Email: config.User.Email}
	author = mergeSignature(author, domain.CommitSignature{Name: config.Author.Name, Email: config.Author.Email})
	author = mergeSignature(author, c.author)
	author = mergeSignature(author, request.Author)

	committer := domain.CommitSignature{Name: config.User.Name, Email: config.User.Email}
	committer = mergeSignature(committer, domain.CommitSignature{Name: config.Committer.Name, Email: config.Committer.Email})
	committer = mergeSignature(committer, c.committer)
	committer = mergeSignature(committer, request.Committer)
	committer = mergeSignature(author, committer)

	now := c.now()
	if author.When.IsZero() {
		author.When = now
	}
	if committer.When.IsZero() {
		committer.When = now
	}
	author.Name = strings.TrimSpace(author.Name)
	author.Email = strings.TrimSpace(author.Email)
	committer.Name = strings.TrimSpace(committer.Name)
	committer.Email = strings.TrimSpace(committer.Email)
	if author.Name == "" || author.Email == "" || committer.Name == "" || committer.Email == "" {
		return domain.CommitSignature{}, domain.CommitSignature{}, ErrAuthorNotConfigured
	}
	return author, committer, nil
}

func mergeSignature(base, override domain.CommitSignature) domain.CommitSignature {
	if override.Name != "" {
		base.Name = override.Name
	}
	if override.Email != "" {
		base.Email = override.Email
	}
	if !override.When.IsZero() {
		base.When = override.When
	}
	return base
}
