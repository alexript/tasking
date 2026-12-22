package ux

import (
	"strings"
	"testing"
)

func TestParseSkillFrontMatter(t *testing.T) {
	content := "---\nname: ux-researcher\ndescription: Research the TUI\nwhenToUse: when UX research is needed\n---\n\n# Instructions\n\nStep one.\n"
	skill, err := ParseSkill([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if !skill.HasFrontMatter {
		t.Fatal("front matter was not detected")
	}
	if skill.Name != "ux-researcher" || skill.Description != "Research the TUI" || skill.WhenToUse != "when UX research is needed" {
		t.Fatalf("front matter = %#v", skill)
	}
	if skill.Instructions != "# Instructions\n\nStep one.\n" {
		t.Fatalf("instructions = %q", skill.Instructions)
	}
}

func TestParseSkillWithoutFrontMatter(t *testing.T) {
	skill, err := ParseSkill([]byte("# Plain skill\n"))
	if err != nil {
		t.Fatal(err)
	}
	if skill.HasFrontMatter || skill.Instructions != "# Plain skill\n" {
		t.Fatalf("skill = %#v", skill)
	}
}

func TestParseSkillUnclosedFrontMatter(t *testing.T) {
	skill, err := ParseSkill([]byte("---\nname: broken\n"))
	if err != nil {
		t.Fatal(err)
	}
	if skill.HasFrontMatter {
		t.Fatal("unclosed front matter was accepted as front matter")
	}
}

func TestParseSkillBrokenFrontMatterYAML(t *testing.T) {
	_, err := ParseSkill([]byte("---\nname: [unclosed\n---\nbody\n"))
	if err == nil || !strings.Contains(err.Error(), "front matter") {
		t.Fatalf("error = %v", err)
	}
}

func TestSkillLinks(t *testing.T) {
	content := []byte("Read [guide](guide.md) and [deep](./references/deep.md#section), see [docs](https://example.com) " +
		"or [mail](mailto:a@b.c), jump [up](../outside.md), repeat [guide](guide.md), title [t](t.md \"Title\"), " +
		"anchor [x](#top), empty [y](), space [s](a%20b.md).\n")
	targets := SkillLinks(content)
	want := []string{"guide.md", "references/deep.md", "../outside.md", "t.md", "a b.md"}
	if len(targets) != len(want) {
		t.Fatalf("targets = %#v", targets)
	}
	for index, target := range want {
		if targets[index] != target {
			t.Fatalf("target %d = %q, want %q", index, targets[index], target)
		}
	}
}

func TestSkillLinksIgnoresSchemes(t *testing.T) {
	for _, target := range []string{"https://example.com/x", "HTTP://EXAMPLE.COM", "mailto:a@b.c", "x:y", "//host/path"} {
		if links := SkillLinks([]byte("[t](" + target + ")")); len(links) != 0 {
			t.Fatalf("target %q produced links %#v", target, links)
		}
	}
}
