package ux

import "testing"

func TestGoalWarnings(t *testing.T) {
	for goal, want := range map[string][]string{
		"Press Ctrl+S to apply the theme":   {"hotkey"},
		"Use the F10 menu and Tab key":      {"hotkey"},
		"Найти сочетание клавиш для выхода": {"hotkey"},
		"The theme changes to dark":         {"result"},
		"Тема станет тёмной":                {"result"},
		"Изучить настройки":                 {},
		"Explore the settings screen":       {},
		"Проверить, как ведёт себя дерево":  {},
	} {
		got := GoalWarnings(goal)
		if len(got) != len(want) {
			t.Fatalf("GoalWarnings(%q) = %#v, want %#v", goal, got, want)
		}
		for index, kind := range want {
			if got[index] != kind {
				t.Fatalf("GoalWarnings(%q) = %#v, want %#v", goal, got, want)
			}
		}
	}
}

func TestFormatGoalLabel(t *testing.T) {
	if label := FormatGoalLabel("Explore the tree"); label != "Explore the tree" {
		t.Fatalf("single line label = %q", label)
	}
	if label := FormatGoalLabel("Изучить меню\nи подсказки"); label != "Изучить меню …" {
		t.Fatalf("multiline label = %q", label)
	}
	if label := FormatGoalLabel("Trailing newline\n"); label != "Trailing newline" {
		t.Fatalf("trailing newline label = %q", label)
	}
}

func TestPersonaSmokeIssues(t *testing.T) {
	ready := Persona{ID: "researcher", Version: 1, Name: "Researcher", Description: "Studies", Experience: "Expert", Goals: []string{"Explore the tree"}}
	if issues := PersonaSmokeIssues(ready, false); len(issues) != 0 {
		t.Fatalf("ready persona issues = %#v", issues)
	}
	if issues := PersonaSmokeIssues(ready, true); len(issues) != 1 || issues[0].Field != "id" {
		t.Fatalf("taken id issues = %#v", issues)
	}

	minimal := Persona{ID: "Bad ID!", Version: 0, Name: "  "}
	issues := PersonaSmokeIssues(minimal, false)
	fields := make([]string, 0, len(issues))
	for _, issue := range issues {
		fields = append(fields, issue.Field)
	}
	want := []string{"id", "version", "name", "description", "experience", "goals"}
	if len(fields) != len(want) {
		t.Fatalf("issues = %#v", issues)
	}
	for index, field := range want {
		if fields[index] != field {
			t.Fatalf("issue %d = %q, want %q", index, fields[index], field)
		}
	}

	blankGoals := ready
	blankGoals.Goals = []string{"  ", "\n"}
	if issues := PersonaSmokeIssues(blankGoals, false); len(issues) != 1 || issues[0].Field != "goals" {
		t.Fatalf("blank goals issues = %#v", issues)
	}
}
