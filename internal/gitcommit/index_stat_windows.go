//go:build windows

package gitcommit

import (
	"syscall"
	"time"

	"github.com/go-git/go-git/v5/plumbing/format/index"
)

func fillIndexEntrySystemInfo(entry *index.Entry, system any) {
	if stat, ok := system.(*syscall.Win32FileAttributeData); ok {
		seconds := stat.CreationTime.Nanoseconds() / int64(time.Second)
		nanoseconds := stat.CreationTime.Nanoseconds() - seconds*int64(time.Second)
		entry.CreatedAt = time.Unix(seconds, nanoseconds)
	}
}
