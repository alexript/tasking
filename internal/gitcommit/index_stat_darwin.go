//go:build darwin

package gitcommit

import (
	"syscall"
	"time"

	"github.com/go-git/go-git/v5/plumbing/format/index"
)

func fillIndexEntrySystemInfo(entry *index.Entry, system any) {
	if stat, ok := system.(*syscall.Stat_t); ok {
		entry.CreatedAt = time.Unix(stat.Atimespec.Unix())
		entry.Dev = uint32(stat.Dev)
		entry.Inode = uint32(stat.Ino)
		entry.UID = stat.Uid
		entry.GID = stat.Gid
	}
}
