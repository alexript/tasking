//go:build !linux
// +build !linux

package gomacs

// Do nothing - no guarantee it will work outside of losenix
func terminalTitle(buf *EditorBuffer) {}
