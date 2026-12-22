package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const skillDocumentWithLinks = "---\nname: ux-researcher\ndescription: Research the TUI\n---\n\n# Skill\n\nRead [guide](guide.md), see [web](https://example.com), jump [up](../outside.md).\n"

func TestSkillWriteIssuesResolveRelativeLinks(t *testing.T) {
	svc := newTestService(t)
	seedUXResource(t, svc, ".agents/skills/ux-researcher/SKILL.md", skillDocumentWithLinks)

	issues, err := svc.SkillWriteIssues(".agents/skills/ux-researcher/notes.md", []byte("# notes\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 2 {
		t.Fatalf("issues = %#v", issues)
	}
	if !strings.Contains(issues[0].Message, "guide.md") || issues[0].Blocking() {
		t.Fatalf("first issue = %#v", issues[0])
	}
	if !strings.Contains(issues[1].Message, "leaves the skill directory") || issues[1].Blocking() {
		t.Fatalf("second issue = %#v", issues[1])
	}

	seedUXResource(t, svc, ".agents/skills/ux-researcher/guide.md", "# guide\n")
	issues, err = svc.SkillWriteIssues(".agents/skills/ux-researcher/notes.md", []byte("# notes\n"))
	if err != nil || len(issues) != 1 || !strings.Contains(issues[0].Message, "leaves the skill directory") {
		t.Fatalf("issues = %#v, %v", issues, err)
	}

	issues, err = svc.SkillWriteIssues(".agents/skills/ux-researcher/SKILL.md", []byte(skillDocumentWithLinks))
	if err != nil || len(issues) != 1 || !strings.Contains(issues[0].Message, "leaves the skill directory") {
		t.Fatalf("SKILL.md issues = %#v, %v", issues, err)
	}

	if issues, err := svc.SkillWriteIssues(".tasking/ux/personas/newcomer.yaml", []byte("x")); err == nil {
		t.Fatalf("non-skill resource issues = %#v", issues)
	}
}

func TestSkillWriteIssuesReportUnusableSkillDocument(t *testing.T) {
	svc := newTestService(t)
	skillPath := filepath.Join(svc.Root(), ".agents", "skills", "ux-researcher")
	if err := os.MkdirAll(skillPath, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(skillPath, "SKILL.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err := svc.SkillWriteIssues(".agents/skills/ux-researcher/notes.md", []byte("# notes\n"))
	if err != nil || len(issues) != 1 || issues[0].Field != "SKILL.md" || !strings.Contains(issues[0].Message, "SKILL.md is empty") {
		t.Fatalf("issues = %#v, %v", issues, err)
	}

	if err := os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte{0x00, 0x01}, 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err = svc.SkillWriteIssues(".agents/skills/ux-researcher/notes.md", []byte("# notes\n"))
	if err != nil || len(issues) != 1 || !strings.Contains(issues[0].Message, "binary") {
		t.Fatalf("issues = %#v, %v", issues, err)
	}

	if err := os.WriteFile(filepath.Join(skillPath, "SKILL.md"), []byte("---\nname: [unclosed\n---\nbody\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err = svc.SkillWriteIssues(".agents/skills/ux-researcher/notes.md", []byte("# notes\n"))
	if err != nil || len(issues) != 1 || !strings.Contains(issues[0].Message, "front matter") {
		t.Fatalf("issues = %#v, %v", issues, err)
	}
}

func TestSkillWriteIssuesMissingSkillDocumentWarns(t *testing.T) {
	svc := newTestService(t)
	issues, err := svc.SkillWriteIssues(".agents/skills/ux-researcher/notes.md", []byte("# notes\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Blocking() || !strings.Contains(issues[0].Message, "has no SKILL.md") {
		t.Fatalf("issues = %#v", issues)
	}
	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: ".agents/skills/ux-researcher/notes.md", Content: []byte("# notes\n")}}); err != nil {
		t.Fatalf("missing SKILL.md must not block unrelated writes: %v", err)
	}
}

func TestWriteUXResourcesRejectsUnusableSkillDocument(t *testing.T) {
	svc := newTestService(t)
	skillName := ".agents/skills/ux-researcher/SKILL.md"

	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: skillName, Content: nil}}); err == nil || !strings.Contains(err.Error(), "skill instructions are empty") {
		t.Fatalf("empty SKILL.md write error = %v", err)
	}
	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: skillName, Content: []byte("---\nname: [unclosed\n---\nbody\n")}}); err == nil || !strings.Contains(err.Error(), "front matter") {
		t.Fatalf("broken front matter write error = %v", err)
	}
	if err := svc.WriteUXResources(t.Context(), []UXResourceInput{{Path: skillName, Content: []byte("---\nname: ux-researcher\ndescription: Research\n---\n# Skill\n")}}); err != nil {
		t.Fatalf("clean SKILL.md write: %v", err)
	}
}

func TestLoadSkillFollowsProjectLoaderContract(t *testing.T) {
	svc := newTestService(t)
	if _, err := svc.LoadSkill(".agents/skills/ux-researcher/notes.md"); err == nil || !strings.Contains(err.Error(), "no SKILL.md") {
		t.Fatalf("missing SKILL.md load error = %v", err)
	}

	seedUXResource(t, svc, ".agents/skills/ux-researcher/SKILL.md", skillDocumentWithLinks)
	skill, err := svc.LoadSkill(".agents/skills/ux-researcher/notes.md")
	if err != nil {
		t.Fatal(err)
	}
	if skill.Name != "ux-researcher" || skill.Description != "Research the TUI" || !skill.HasFrontMatter {
		t.Fatalf("skill = %#v", skill)
	}
	if !strings.Contains(skill.Instructions, "Read [guide](guide.md)") {
		t.Fatalf("instructions = %q", skill.Instructions)
	}

	if _, err := svc.LoadSkill(".tasking/ux/personas/newcomer.yaml"); err == nil {
		t.Fatal("non-skill resource was loaded as a skill")
	}

	if err := os.WriteFile(filepath.Join(svc.Root(), ".agents", "skills", "ux-researcher", "SKILL.md"), []byte{0x00, 0x01}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.LoadSkill(".agents/skills/ux-researcher/notes.md"); err == nil || !strings.Contains(err.Error(), "binary") {
		t.Fatalf("binary SKILL.md load error = %v", err)
	}
}

func TestSkillDocumentVersionsServeNewResearchRuns(t *testing.T) {
	svc := newTestService(t)
	skillName := ".agents/skills/ux-researcher/SKILL.md"
	seedUXResource(t, svc, skillName, skillDocumentWithLinks)
	first, err := svc.ReadUXResource(skillName)
	if err != nil {
		t.Fatal(err)
	}

	updated := "---\nname: ux-researcher\ndescription: Research the updated TUI\n---\n\n# Skill v2\n"
	seedUXResource(t, svc, skillName, updated)
	second, err := svc.ReadUXResource(skillName)
	if err != nil {
		t.Fatal(err)
	}
	if !second.Version.Exists || first.Version.Digest == second.Version.Digest {
		t.Fatalf("saving did not create a new version: %#v vs %#v", first.Version, second.Version)
	}
	if string(second.Content) != updated {
		t.Fatalf("content = %q", second.Content)
	}
	skill, err := svc.LoadSkill(skillName)
	if err != nil || skill.Description != "Research the updated TUI" || skill.Instructions != "# Skill v2\n" {
		t.Fatalf("skill = %#v, %v", skill, err)
	}
}

func TestSkillWriteIssuesRejectedThroughWriter(t *testing.T) {
	svc := newTestService(t)
	seedUXResource(t, svc, ".agents/skills/ux-researcher/SKILL.md", skillDocumentWithLinks)

	if _, err := svc.SkillWriteIssues(".agents/skills/other-skill/notes.md", []byte("# x\n")); err == nil {
		t.Fatal("unmanaged skill path was accepted")
	}
	if _, err := svc.SkillWriteIssues(".agents/skills/ux-researcher/../ux-researcher/notes.md", []byte("# x\n")); err == nil {
		t.Fatal("traversal skill path was accepted")
	}

	symlink := filepath.Join(svc.Root(), ".agents", "skills", "ux-researcher", "SKILL.md")
	outside := filepath.Join(svc.Root(), "outside-skill.md")
	if err := os.WriteFile(outside, []byte("outside\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(symlink); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, symlink); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SkillWriteIssues(".agents/skills/ux-researcher/notes.md", []byte("# notes\n")); err == nil {
		t.Fatal("symlinked SKILL.md was accepted")
	}
	if _, err := svc.LoadSkill(".agents/skills/ux-researcher/notes.md"); err == nil {
		t.Fatal("symlinked SKILL.md was loaded")
	}
}
