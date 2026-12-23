package ux

import (
	"strings"
	"testing"
)

func TestValidateResourceIssuesCollectsAllProblems(t *testing.T) {
	content := "id: newcomer\nversion: 1\nunknown: true\n"
	issues, err := ValidateResourceIssues(".tasking/ux/personas/newcomer.yaml", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 2 {
		t.Fatalf("issues = %#v", issues)
	}
	if issues[0].Field != "unknown" || issues[0].Line != 3 || issues[0].Message != "unknown field" {
		t.Fatalf("first issue = %#v", issues[0])
	}
	if issues[1].Field != "name" || issues[1].Line != 1 || !strings.Contains(issues[1].Message, "name is required") {
		t.Fatalf("second issue = %#v", issues[1])
	}
}

func TestValidateResourceIssuesScenarioSemantics(t *testing.T) {
	content := "id: explore\nversion: 1\ngoal: Explore\nfixture:\n  version: 1\n  entities:\n    - id: epic\n      kind: vehicle\n      title: Epic\nsuccess_criteria:\n  - id: c1\n    description: Works\n  - id: c1\n    description: Again\nmax_steps: 10\n"
	issues, err := ValidateResourceIssues(".tasking/ux/scenarios/explore.yaml", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Field != "fixture.entities[0].kind" || issues[0].Line != 8 {
		t.Fatalf("fixture issue = %#v", issues)
	}

	content = "id: explore\nversion: 1\ngoal: Explore\nfixture:\n  version: 1\n  entities:\n    - id: epic\n      kind: epic\n      title: Epic\nsuccess_criteria:\n  - id: c1\n    description: Works\n    expected: OK\n  - id: c1\n    description: Again\n    expected: OK\nmax_steps: 10\n"
	issues, err = ValidateResourceIssues(".tasking/ux/scenarios/explore.yaml", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Field != "success_criteria[1].id" || issues[0].Line != 14 {
		t.Fatalf("duplicate issue = %#v", issues)
	}
}

func TestValidateResourceIssuesMissingRequiredField(t *testing.T) {
	content := "id: newcomer\nversion: 2\nname: Newcomer\n"
	issues, err := ValidateResourceIssues(".tasking/ux/personas/newcomer.yaml", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Field != "version" || issues[0].Line != 2 {
		t.Fatalf("issues = %#v", issues)
	}
}

func TestValidateResourceIssuesMissingCriteria(t *testing.T) {
	content := "id: explore\nversion: 1\ngoal: Explore\nfixture:\n  version: 1\n  entities:\n    - id: epic\n      kind: epic\n      title: Epic\nmax_steps: 10\n"
	issues, err := ValidateResourceIssues(".tasking/ux/scenarios/explore.yaml", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Field != "success_criteria" || issues[0].Line != 1 {
		t.Fatalf("issues = %#v", issues)
	}
}

func TestValidateResourceIssuesMalformedYAML(t *testing.T) {
	issues, err := ValidateResourceIssues(".tasking/ux/personas/broken.yaml", []byte("id: [unclosed\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Field != "document" {
		t.Fatalf("issues = %#v", issues)
	}
}

func TestValidateResourceIssuesSkillFrontMatter(t *testing.T) {
	issues, err := ValidateResourceIssues(".agents/skills/ux-researcher/SKILL.md", []byte("# Skill\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Field != "front_matter" || issues[0].Blocking() {
		t.Fatalf("issues = %#v, %v", issues, err)
	}

	issues, err = ValidateResourceIssues(".agents/skills/ux-researcher/SKILL.md",
		[]byte("---\nname: ux-researcher\ndescription: Research\n---\nbody\n"))
	if err != nil || len(issues) != 0 {
		t.Fatalf("issues = %#v, %v", issues, err)
	}

	issues, err = ValidateResourceIssues(".agents/skills/ux-researcher/SKILL.md",
		[]byte("---\nname: \"\"\ndescription: Research\n---\nbody\n"))
	if err != nil || len(issues) != 1 || issues[0].Field != "front_matter.name" || issues[0].Blocking() {
		t.Fatalf("issues = %#v, %v", issues, err)
	}

	issues, err = ValidateResourceIssues(".agents/skills/ux-researcher/SKILL.md",
		[]byte("---\nname: [unclosed\n---\nbody\n"))
	if err != nil || len(issues) != 1 || issues[0].Field != "front_matter" || !issues[0].Blocking() {
		t.Fatalf("issues = %#v, %v", issues, err)
	}

	issues, err = ValidateResourceIssues(".agents/skills/ux-researcher/notes.md", []byte("# notes\n"))
	if err != nil || len(issues) != 0 {
		t.Fatalf("non-SKILL.md file issues = %#v, %v", issues, err)
	}
	if _, err := ValidateResourceIssues("outside/file.yaml", []byte("x: 1")); err == nil {
		t.Fatal("unmanaged resource was accepted")
	}
}

func TestResourceKindForArchivePaths(t *testing.T) {
	if kind, ok := ResourceKindForPath(".tasking/ux/archive/personas/old.yaml"); !ok || kind != ResourcePersona {
		t.Fatalf("archived persona kind = %q, %v", kind, ok)
	}
	if kind, ok := ResourceKindForPath(".tasking/ux/archive/skills/ux-researcher/notes.md"); !ok || kind != ResourceSkill {
		t.Fatalf("archived skill kind = %q, %v", kind, ok)
	}
	if _, err := RestoreResourcePath(".tasking/ux/archive/baselines/main.json"); err == nil {
		t.Fatal("archived baseline restored without error")
	}
}
