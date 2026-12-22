package ux

import (
	"strings"
	"testing"
)

func TestResourceFileTypeClassification(t *testing.T) {
	cases := map[string]struct {
		content []byte
		want    FileType
	}{
		"empty":        {nil, FileTypeText},
		"text":         {[]byte("# Skill\nplain instructions\n"), FileTypeText},
		"unicode":      {[]byte("инструкция テスト\n"), FileTypeText},
		"nul byte":     {[]byte("text\x00more"), FileTypeBinary},
		"late nul":     {append([]byte("leading text"), append(make([]byte, 9000), 0)...), FileTypeBinary},
		"invalid utf8": {[]byte{0xff, 0xfe, 0xfd}, FileTypeBinary},
	}
	for name, testCase := range cases {
		if got := ResourceFileType(testCase.content); got != testCase.want {
			t.Fatalf("%s: type = %q, expected %q", name, got, testCase.want)
		}
	}
}

func TestDetectSecretsFindsKnownPatterns(t *testing.T) {
	content := "# notes\n" +
		"key = AKIAIOSFODNN7EXAMPLE\n" +
		"-----BEGIN RSA PRIVATE KEY-----\n" +
		"token: ghp_0123456789abcdefghij\n" +
		"slack xoxb-123456789012-abcdefghij\n" +
		"glpat-0123456789abcdefghij\n" +
		"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJVadQ\n" +
		"sk-0123456789abcdefghij\n" +
		"password: supersecret123\n"
	findings := DetectSecrets([]byte(content))
	if len(findings) != 8 {
		t.Fatalf("findings = %#v", findings)
	}
	expectedLines := []int{2, 3, 4, 5, 6, 7, 8, 9}
	for index, finding := range findings {
		if finding.Line != expectedLines[index] {
			t.Fatalf("finding %d line = %d, expected %d (%#v)", index, finding.Line, expectedLines[index], findings)
		}
	}
	kinds := map[string]bool{}
	for _, finding := range findings {
		kinds[finding.Kind] = true
	}
	for _, kind := range []string{"AWS access key ID", "private key block", "GitHub token", "Slack token", "GitLab token", "JWT", "API key", "credential assignment"} {
		if !kinds[kind] {
			t.Fatalf("missing kind %q in %#v", kind, findings)
		}
	}
}

func TestDetectSecretsDeduplicatesSameLine(t *testing.T) {
	findings := DetectSecrets([]byte("a = AKIAIOSFODNN7EXAMPLE b = AKIAIOSFODNN7EXAMPLE\n"))
	if len(findings) != 1 || findings[0].Line != 1 || findings[0].Kind != "AWS access key ID" {
		t.Fatalf("findings = %#v", findings)
	}
}

func TestDetectSecretsIgnoresCleanInstructions(t *testing.T) {
	clean := "# UX research skill\n" +
		"1. Start the session with tasking_ux_start.\n" +
		"2. Record every observation with evidence.\n" +
		"The persona name is Newcomer and the scenario goal is Explore.\n"
	if findings := DetectSecrets([]byte(clean)); len(findings) != 0 {
		t.Fatalf("unexpected findings %#v", findings)
	}
}

func TestValidateResourceIssuesSkillFiles(t *testing.T) {
	issues := validateSkillIssues(".agents/skills/x/SKILL.md", []byte("# Skill\n"))
	if len(issues) != 1 || issues[0].Field != "front_matter" || issues[0].Blocking() {
		t.Fatalf("plain skill issues = %#v", issues)
	}
	issues = validateSkillIssues(".agents/skills/x/SKILL.md", []byte("---\nname: x\ndescription: d\n---\nbody\n"))
	if len(issues) != 0 {
		t.Fatalf("clean skill issues = %#v", issues)
	}
	issues = validateSkillIssues(".agents/skills/x/SKILL.md", nil)
	if len(issues) != 1 || !issues[0].Blocking() || issues[0].Message != "skill instructions are empty" {
		t.Fatalf("empty skill issues = %#v", issues)
	}
	if issues := validateSkillIssues(".agents/skills/x/notes.md", nil); len(issues) != 0 {
		t.Fatalf("empty helper issues = %#v", issues)
	}
	issues = validateSkillIssues(".agents/skills/x/data.bin", []byte{0x00, 0x01})
	if len(issues) != 1 || !issues[0].Blocking() || issues[0].Message != "binary content cannot be edited as text" {
		t.Fatalf("binary issues = %#v", issues)
	}
}

func TestValidateResourceIssuesSecretsAreWarnings(t *testing.T) {
	issues, err := ValidateResourceIssues(".agents/skills/ux-researcher/SKILL.md", []byte("---\nname: ux-researcher\ndescription: Research\n---\n# Skill\ntoken: ghp_0123456789abcdefghij\n"))
	if err != nil {
		t.Fatalf("ValidateResourceIssues: %v", err)
	}
	if len(issues) != 1 {
		t.Fatalf("issues = %#v", issues)
	}
	if issues[0].Blocking() || issues[0].Line != 6 || issues[0].Severity != SeverityWarning {
		t.Fatalf("secret issue = %#v", issues[0])
	}
	if !strings.Contains(issues[0].Message, "GitHub token") {
		t.Fatalf("message = %q", issues[0].Message)
	}
}

func TestValidateResourceIssuesPersonaSecretWarning(t *testing.T) {
	content := []byte("id: newcomer\nversion: 1\nname: Newcomer\ndescription: api_key = 0123456789abcdef\n")
	issues, err := ValidateResourceIssues(".tasking/ux/personas/newcomer.yaml", content)
	if err != nil {
		t.Fatalf("ValidateResourceIssues: %v", err)
	}
	if len(issues) != 1 {
		t.Fatalf("issues = %#v", issues)
	}
	if issues[0].Blocking() || issues[0].Line != 4 {
		t.Fatalf("secret issue = %#v", issues[0])
	}
}
