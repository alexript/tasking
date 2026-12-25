package buildinfo

import (
	"runtime/debug"
	"testing"
)

func setCommit(t *testing.T, value string) {
	t.Helper()
	original := Commit
	t.Cleanup(func() { Commit = original })
	Commit = value
}

func TestCommitDigestPrefersInjectedValue(t *testing.T) {
	setCommit(t, "0123456789abcdef0123456789abcdef01234567")
	if digest := CommitDigest(); digest != Commit {
		t.Fatalf("CommitDigest() = %q, want injected %q", digest, Commit)
	}
}

func TestCommitDigestFallsBackToVCSStamping(t *testing.T) {
	setCommit(t, "")
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("ReadBuildInfo unavailable")
	}
	revision := ""
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			revision = setting.Value
		}
	}
	if digest := CommitDigest(); digest != revision {
		t.Fatalf("CommitDigest() = %q, want vcs.revision %q", digest, revision)
	}
}

func TestShort(t *testing.T) {
	if short := Short("0123456789abcdef0123456789abcdef01234567"); short != "0123456789ab" {
		t.Fatalf("Short() = %q", short)
	}
	if short := Short("abc"); short != "abc" {
		t.Fatalf("Short() = %q", short)
	}
	if short := Short(""); short != "" {
		t.Fatalf("Short() = %q", short)
	}
}

func TestVersionWithCommit(t *testing.T) {
	setCommit(t, "0123456789abcdef0123456789abcdef01234567")
	if version := VersionWithCommit("1.2.3"); version != "1.2.3+0123456789ab" {
		t.Fatalf("VersionWithCommit = %q", version)
	}
	setCommit(t, "")
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("ReadBuildInfo unavailable")
	}
	revision := ""
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			revision = setting.Value
		}
	}
	want := "dev"
	if revision != "" {
		want = "dev+" + Short(revision)
	}
	if version := VersionWithCommit("dev"); version != want {
		t.Fatalf("VersionWithCommit = %q, want %q", version, want)
	}
}
