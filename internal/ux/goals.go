package ux

import (
	"regexp"
	"strings"
)

// Goal warning kinds returned by GoalWarnings.
const (
	GoalWarningHotkey = "hotkey"
	GoalWarningResult = "result"
)

var (
	goalHotkeyPattern = regexp.MustCompile(
		`(?i)\b(ctrl|control|alt|shift|cmd|meta|option)\s*\+|\b(f[1-9]|f1[0-2]|tab|enter|escape|esc|backspace|delete|space|home|end|page ?up|page ?down|insert|hotkeys?)\b|` +
			`(?i)(?:^|\s)(?:стрелк\w*|клавиш\w*|сочетан\w*|горяч\w*)`)
	goalResultPattern = regexp.MustCompile(
		`(?i)\b(will|shall|should|must|changes? to|becomes?|appears?|disappears?|is (shown|displayed|visible)|are (shown|displayed|visible))\b|` +
			`(?i)(?:^|\s)(?:изменит\w*|появит\w*|исчезн\w*|стан\w*|должен|должна|должно|будет|будут|отобразит\w*|показывает\w*)`)
)

// GoalWarnings returns advisory kinds for a persona goal text: hotkey
// instructions and predetermined results bias an observational researcher.
// The goal text itself is never rewritten.
func GoalWarnings(goal string) []string {
	var kinds []string
	if goalHotkeyPattern.MatchString(goal) {
		kinds = append(kinds, GoalWarningHotkey)
	}
	if goalResultPattern.MatchString(goal) {
		kinds = append(kinds, GoalWarningResult)
	}
	return kinds
}

// FormatGoalLabel renders a goal for a single-line list item: the first line
// plus an ellipsis marker when the goal continues on further lines.
func FormatGoalLabel(goal string) string {
	lines := strings.Split(strings.ReplaceAll(strings.TrimRight(goal, "\n"), "\r\n", "\n"), "\n")
	label := strings.TrimSpace(lines[0])
	if len(lines) > 1 && strings.TrimSpace(strings.Join(lines[1:], " ")) != "" {
		label += " …"
	}
	return label
}
