//go:build !linux && !darwin && !windows

package gitcommit

import "github.com/go-git/go-git/v5/plumbing/format/index"

func fillIndexEntrySystemInfo(_ *index.Entry, _ any) {}
