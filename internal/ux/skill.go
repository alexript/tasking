package ux

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Skill is the loadable form of a project research skill: the YAML front
// matter and Markdown instructions of a SKILL.md file, following the
// project skill loader contract.
type Skill struct {
	Name           string
	Description    string
	WhenToUse      string
	HasFrontMatter bool
	Instructions   string
}

type skillFrontMatter struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	WhenToUse   string `yaml:"whenToUse"`
}

// ParseSkill parses SKILL.md content: an optional leading YAML front matter
// block delimited by --- lines followed by Markdown instructions. Content
// without a closed front matter block is treated as plain instructions.
func ParseSkill(content []byte) (Skill, error) {
	skill := Skill{Instructions: string(content)}
	lines := strings.Split(skill.Instructions, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return skill, nil
	}
	closing := -1
	for index := 1; index < len(lines); index++ {
		switch strings.TrimSpace(lines[index]) {
		case "---", "...":
			closing = index
		}
		if closing >= 0 {
			break
		}
	}
	if closing < 0 {
		return skill, nil
	}
	var front skillFrontMatter
	if err := yaml.Unmarshal([]byte(strings.Join(lines[1:closing], "\n")), &front); err != nil {
		return skill, fmt.Errorf("parse skill front matter: %w", err)
	}
	skill.Name = front.Name
	skill.Description = front.Description
	skill.WhenToUse = front.WhenToUse
	skill.HasFrontMatter = true
	skill.Instructions = strings.TrimPrefix(strings.Join(lines[closing+1:], "\n"), "\n")
	return skill, nil
}

var markdownLinkPattern = regexp.MustCompile(`\[[^\]\n]*\]\(([^)\s]+)(?:[ \t]+"[^"]*")?\)`)

// SkillLinks returns the file targets of relative Markdown links in content,
// deduplicated in first-appearance order and cleaned of ./ prefixes. Targets
// with a URL scheme, pure anchors and empty targets are skipped, and
// #fragments are stripped.
func SkillLinks(content []byte) []string {
	var targets []string
	seen := map[string]bool{}
	for _, match := range markdownLinkPattern.FindAllSubmatch(content, -1) {
		target := strings.SplitN(string(match[1]), "#", 2)[0]
		if target == "" || hasURLScheme(target) || strings.HasPrefix(target, "//") {
			continue
		}
		if unescaped, err := url.PathUnescape(target); err == nil {
			target = unescaped
		}
		target = path.Clean(target)
		if seen[target] {
			continue
		}
		seen[target] = true
		targets = append(targets, target)
	}
	return targets
}

func hasURLScheme(target string) bool {
	colon := strings.Index(target, ":")
	if colon <= 0 {
		return false
	}
	for _, r := range target[:colon] {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '+', r == '-', r == '.':
		default:
			return false
		}
	}
	return true
}
