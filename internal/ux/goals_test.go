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
