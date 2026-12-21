package ux

import (
	"bytes"
	"regexp"
	"strings"
	"unicode/utf8"
)

type FileType string

const (
	FileTypeText   FileType = "text"
	FileTypeBinary FileType = "binary"
)

func ResourceFileType(content []byte) FileType {
	if len(content) == 0 {
		return FileTypeText
	}
	if bytes.IndexByte(content, 0) >= 0 {
		return FileTypeBinary
	}
	if !utf8.Valid(content) {
		return FileTypeBinary
	}
	return FileTypeText
}

type SecretFinding struct {
	Line int
	Kind string
}

type secretPattern struct {
	kind  string
	match *regexp.Regexp
}

var secretPatterns = []secretPattern{
	{kind: "AWS access key ID", match: regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{kind: "private key block", match: regexp.MustCompile(`(?i)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)},
	{kind: "GitHub token", match: regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`)},
	{kind: "Slack token", match: regexp.MustCompile(`xox[baprs]-[A-Za-z0-9-]{10,}`)},
	{kind: "GitLab token", match: regexp.MustCompile(`glpat-[A-Za-z0-9_-]{20,}`)},
	{kind: "JWT", match: regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{5,}`)},
	{kind: "API key", match: regexp.MustCompile(`\bsk-[A-Za-z0-9]{20,}\b`)},
	{kind: "credential assignment", match: regexp.MustCompile(`(?i)\b(api[_-]?key|secret|token|password|passwd)\b["']?\s*[:=]\s*["']?[^\s"']{8,}`)},
}

func DetectSecrets(content []byte) []SecretFinding {
	if len(content) == 0 {
		return nil
	}
	var findings []SecretFinding
	generic := secretPatterns[len(secretPatterns)-1]
	for index, line := range strings.Split(string(content), "\n") {
		seen := map[string]bool{}
		for _, pattern := range secretPatterns {
			if seen[pattern.kind] || !pattern.match.MatchString(line) {
				continue
			}
			if pattern == generic && len(seen) > 0 {
				continue
			}
			seen[pattern.kind] = true
			findings = append(findings, SecretFinding{Line: index + 1, Kind: pattern.kind})
		}
	}
	return findings
}
