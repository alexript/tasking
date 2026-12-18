package domain

import (
	"context"
	"time"
)

type CommitFileMode uint32

const (
	CommitFileModeRegular    CommitFileMode = 0100644
	CommitFileModeExecutable CommitFileMode = 0100755
)

type CommitSignature struct {
	Name  string
	Email string
	When  time.Time
}

type CommitChange struct {
	Path    string
	Content []byte
	Mode    CommitFileMode
	Remove  bool
}

type CommitRequest struct {
	Operation    string
	Message      string
	Changes      []CommitChange
	Author       CommitSignature
	Committer    CommitSignature
	ExpectedHead string
}

type CommitResult struct {
	CommitHash string
	TreeHash   string
	Message    string
	Paths      []string
	Created    bool
}

type Committer interface {
	Commit(context.Context, CommitRequest) (CommitResult, error)
}
