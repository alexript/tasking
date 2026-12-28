package tui

import (
	"fmt"
	"strings"
	"unicode"
)

func (s *LogicSourcesScreen) goToDefinition(row, column int) {
	if s.active == nil {
		return
	}
	name := logicSymbolAt(s.active.content, row, column)
	if name == "" {
		s.app.setError(fmt.Errorf("logic: no definition name at the cursor"))
		return
	}
	origin, ok := s.app.Service.LogicDefinitionByName(name)
	if !ok {
		s.app.setError(fmt.Errorf("logic: no active definition named %q", name))
		return
	}
	if err := s.openLogicLocation(origin.Layer, origin.File, origin.Line); err != nil {
		s.app.setError(err)
	}
}

func logicSymbolAt(content string, row, column int) string {
	lines := strings.Split(content, "\n")
	if row < 0 || row >= len(lines) {
		return ""
	}
	line := []rune(lines[row])
	if len(line) == 0 {
		return ""
	}
	if column < 0 {
		column = 0
	}
	if column >= len(line) {
		column = len(line) - 1
	}
	if column > 0 && (column >= len(line) || !logicSymbolRune(line[column])) {
		column--
	}
	if column >= 0 && logicSymbolRune(line[column]) {
		start, end := column, column+1
		for start > 0 && logicSymbolRune(line[start-1]) {
			start--
		}
		for end < len(line) && logicSymbolRune(line[end]) {
			end++
		}
		return string(line[start:end])
	}
	for index, char := range line {
		if char != '(' {
			continue
		}
		start := index + 1
		for start < len(line) && unicode.IsSpace(line[start]) {
			start++
		}
		end := start
		for end < len(line) && logicSymbolRune(line[end]) {
			end++
		}
		if end > start {
			candidate := string(line[start:end])
			switch candidate {
			case "defn", "def", "defmac":
				continue
			}
			return candidate
		}
	}
	return ""
}

func logicSymbolRune(char rune) bool {
	return char == '_' || unicode.IsLetter(char) || unicode.IsDigit(char)
}
