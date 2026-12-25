package buildinfo

import (
	"runtime/debug"
	"strings"
)

// Commit is the source commit digest the binary was built from. Release
// builds inject it via -ldflags; development builds fall back to the VCS
// stamping that `go build` embeds automatically.
var Commit = ""

// CommitDigest returns the commit digest embedded in the binary, or an
// empty string when the build carries no VCS information.
func CommitDigest() string {
	if Commit != "" {
		return Commit
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			return setting.Value
		}
	}
	return ""
}

// Short shortens a digest to the conventional 12-character prefix.
func Short(digest string) string {
	if len(digest) > 12 {
		return digest[:12]
	}
	return digest
}

// VersionWithCommit appends the short commit digest to a version string
// when the build carries VCS information.
func VersionWithCommit(version string) string {
	digest := CommitDigest()
	if digest == "" {
		return version
	}
	return version + "+" + Short(digest)
}

// IsHexDigest reports whether value looks like a full commit digest.
func IsHexDigest(value string) bool {
	if len(value) != 40 {
		return false
	}
	for _, r := range strings.ToLower(value) {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
