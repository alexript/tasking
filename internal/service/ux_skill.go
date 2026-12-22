package service

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

// SkillWriteIssues returns the issues that apply to saving the skill resource
// at name with content, beyond the per-file checks of ux.ValidateResourceIssues:
// the structure of the skill directory (presence and readability of SKILL.md)
// and the resolution of the relative links of the effective SKILL.md. Link
// targets equal to the file being saved count as resolved.
func (s *Service) SkillWriteIssues(name string, content []byte) ([]ux.ResourceIssue, error) {
	if kind, ok := ux.ResourceKindForPath(name); !ok || kind != ux.ResourceSkill {
		return nil, fmt.Errorf("UX resource %q is not a skill resource", name)
	}
	if _, err := managedUXResourcePath(s.root, name); err != nil {
		return nil, err
	}
	dir := path.Dir(name)
	skillPath := path.Join(dir, "SKILL.md")
	if path.Base(name) == "SKILL.md" {
		return s.skillLinkIssues(dir, skillPath, content, name), nil
	}
	skillContent, err := s.readSkillInstructions(skillPath)
	if err != nil {
		return nil, err
	}
	if skillContent == nil {
		return []ux.ResourceIssue{{
			Path: name, Field: "SKILL.md", Severity: ux.SeverityWarning,
			Message: fmt.Sprintf("skill directory %s has no SKILL.md; create it so the skill loader can find the skill", dir),
		}}, nil
	}
	var issues []ux.ResourceIssue
	skillIssue := func(message string) {
		issues = append(issues, ux.ResourceIssue{Path: name, Field: "SKILL.md", Severity: ux.SeverityWarning, Message: message})
	}
	switch {
	case ux.ResourceFileType(skillContent) == ux.FileTypeBinary:
		skillIssue("SKILL.md is binary and cannot be loaded")
	case strings.TrimSpace(string(skillContent)) == "":
		skillIssue("SKILL.md is empty")
	default:
		if _, err := ux.ParseSkill(skillContent); err != nil {
			skillIssue(err.Error())
		}
	}
	return append(issues, s.skillLinkIssues(dir, skillPath, skillContent, name)...), nil
}

func (s *Service) skillLinkIssues(dir, skillPath string, content []byte, pending string) []ux.ResourceIssue {
	var issues []ux.ResourceIssue
	for _, target := range ux.SkillLinks(content) {
		resolved := path.Join(dir, target)
		if resolved == dir || !strings.HasPrefix(resolved, dir+"/") {
			issues = append(issues, ux.ResourceIssue{
				Path: skillPath, Field: "link", Severity: ux.SeverityWarning,
				Message: fmt.Sprintf("relative link %q leaves the skill directory", target),
			})
			continue
		}
		if resolved == pending {
			continue
		}
		resolvedPath, err := storage.ResolveManagedResourcePath(s.root, filepath.Join(s.root, filepath.FromSlash(resolved)))
		if err != nil {
			issues = append(issues, ux.ResourceIssue{
				Path: skillPath, Field: "link", Severity: ux.SeverityWarning,
				Message: fmt.Sprintf("relative link %q is not readable: %v", target, err),
			})
			continue
		}
		if _, err := os.Stat(resolvedPath); err != nil {
			issues = append(issues, ux.ResourceIssue{
				Path: skillPath, Field: "link", Severity: ux.SeverityWarning,
				Message: fmt.Sprintf("relative link %q has no target file", target),
			})
		}
	}
	return issues
}

// LoadSkill loads the skill containing the given managed skill resource path:
// it reads SKILL.md from the resource directory and parses it following the
// project skill loader contract.
func (s *Service) LoadSkill(name string) (ux.Skill, error) {
	if kind, ok := ux.ResourceKindForPath(name); !ok || kind != ux.ResourceSkill {
		return ux.Skill{}, fmt.Errorf("UX resource %q is not a skill resource", name)
	}
	if _, err := managedUXResourcePath(s.root, name); err != nil {
		return ux.Skill{}, err
	}
	content, err := s.readSkillInstructions(path.Join(path.Dir(name), "SKILL.md"))
	if err != nil {
		return ux.Skill{}, err
	}
	dir := path.Dir(name)
	if content == nil {
		return ux.Skill{}, fmt.Errorf("load skill %s: skill directory has no SKILL.md", dir)
	}
	if ux.ResourceFileType(content) == ux.FileTypeBinary {
		return ux.Skill{}, fmt.Errorf("load skill %s: SKILL.md is binary and cannot be read", dir)
	}
	skill, err := ux.ParseSkill(content)
	if err != nil {
		return ux.Skill{}, fmt.Errorf("load skill %s: %w", dir, err)
	}
	return skill, nil
}

func (s *Service) readSkillInstructions(skillPath string) ([]byte, error) {
	resolved, err := storage.ResolveManagedResourcePath(s.root, filepath.Join(s.root, filepath.FromSlash(skillPath)))
	if err != nil {
		return nil, fmt.Errorf("read skill %s: %w", skillPath, err)
	}
	_, content, err := storage.ReadResourceFile(resolved)
	if err != nil {
		return nil, fmt.Errorf("read skill %s: %w", skillPath, err)
	}
	return content, nil
}

// validateSkillWrites rejects saving SKILL.md content that the project skill
// loader cannot use: empty instructions and unreadable front matter.
func (s *Service) validateSkillWrites(resources []UXResourceInput) error {
	for _, resource := range resources {
		kind, ok := ux.ResourceKindForPath(resource.Path)
		if !ok || kind != ux.ResourceSkill || path.Base(resource.Path) != "SKILL.md" {
			continue
		}
		issues, err := ux.ValidateResourceIssues(resource.Path, resource.Content)
		if err != nil {
			return err
		}
		for _, issue := range issues {
			if issue.Blocking() {
				return fmt.Errorf("skill %q: %s", resource.Path, issue.String())
			}
		}
	}
	return nil
}
