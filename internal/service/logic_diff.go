package service

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/logic"
)

const (
	LogicDiffContext = "context"
	LogicDiffAdded   = "added"
	LogicDiffRemoved = "removed"
)

type LogicDiffSide struct {
	Layer      logic.Layer
	File       string
	Definition string
	Content    string
	Exists     bool
}

type LogicDiffLine struct {
	Kind    string
	Text    string
	OldLine int
	NewLine int
}

type LogicDiffReport struct {
	Left  LogicDiffSide
	Right LogicDiffSide
	Lines []LogicDiffLine
	Equal bool
}

func (s *Service) DiffLogicSource(source, target logic.Layer, name string) (LogicDiffReport, error) {
	if err := validateLogicSourceName(name); err != nil {
		return LogicDiffReport{}, err
	}
	if err := validateLogicDiffLayers(source, target); err != nil {
		return LogicDiffReport{}, err
	}
	report := LogicDiffReport{
		Left:  LogicDiffSide{Layer: source, File: name},
		Right: LogicDiffSide{Layer: target, File: name},
	}
	for _, group := range s.LogicSources().Groups {
		for _, file := range group.Files {
			if file.Name != name {
				continue
			}
			switch group.Layer {
			case source:
				report.Left.Content = file.Content
				report.Left.Exists = true
			case target:
				report.Right.Content = file.Content
				report.Right.Exists = true
			}
		}
	}
	report.Lines, report.Equal = diffLogicText(report.Left.Content, report.Right.Content)
	return report, nil
}

func (s *Service) DiffLogicDefinition(source, target logic.Layer, name string) (LogicDiffReport, error) {
	if name == "" {
		return LogicDiffReport{}, fmt.Errorf("logic: definition name is required")
	}
	if err := validateLogicDiffLayers(source, target); err != nil {
		return LogicDiffReport{}, err
	}
	report := LogicDiffReport{
		Left:  LogicDiffSide{Layer: source, Definition: name},
		Right: LogicDiffSide{Layer: target, Definition: name},
	}
	for _, group := range s.LogicSources().Groups {
		for _, file := range group.Files {
			for _, definition := range logic.ScanDefinitions(file.Content) {
				if definition.Name != name {
					continue
				}
				content := logic.DefinitionContent(file.Content, definition)
				switch group.Layer {
				case source:
					report.Left.File = file.Name
					report.Left.Content = content
					report.Left.Exists = content != ""
				case target:
					report.Right.File = file.Name
					report.Right.Content = content
					report.Right.Exists = content != ""
				}
			}
		}
	}
	report.Lines, report.Equal = diffLogicText(report.Left.Content, report.Right.Content)
	return report, nil
}

func validateLogicDiffLayers(source, target logic.Layer) error {
	valid := func(layer logic.Layer) bool {
		return layer == logic.LayerBuiltin || layer == logic.LayerPersonal || layer == logic.LayerProject
	}
	if !valid(source) || !valid(target) || source == target {
		return fmt.Errorf("logic: diff requires two distinct layers: builtin, personal, project")
	}
	return nil
}

func diffLogicText(left, right string) ([]LogicDiffLine, bool) {
	leftLines := splitLogicDiffLines(left)
	rightLines := splitLogicDiffLines(right)
	if len(leftLines)*len(rightLines) > 4000000 {
		return diffLogicFallback(leftLines, rightLines), left == right
	}
	widths := make([][]int, len(leftLines)+1)
	for i := range widths {
		widths[i] = make([]int, len(rightLines)+1)
	}
	for i := len(leftLines) - 1; i >= 0; i-- {
		for j := len(rightLines) - 1; j >= 0; j-- {
			if leftLines[i] == rightLines[j] {
				widths[i][j] = widths[i+1][j+1] + 1
			} else {
				widths[i][j] = max(widths[i+1][j], widths[i][j+1])
			}
		}
	}
	lines := []LogicDiffLine{}
	oldLine, newLine := 1, 1
	for oldLine <= len(leftLines) || newLine <= len(rightLines) {
		i, j := oldLine-1, newLine-1
		switch {
		case i < len(leftLines) && j < len(rightLines) && leftLines[i] == rightLines[j]:
			lines = append(lines, LogicDiffLine{Kind: LogicDiffContext, Text: leftLines[i], OldLine: oldLine, NewLine: newLine})
			oldLine++
			newLine++
		case j < len(rightLines) && (i == len(leftLines) || widths[i][j+1] > widths[i+1][j]):
			lines = append(lines, LogicDiffLine{Kind: LogicDiffAdded, Text: rightLines[j], NewLine: newLine})
			newLine++
		default:
			lines = append(lines, LogicDiffLine{Kind: LogicDiffRemoved, Text: leftLines[i], OldLine: oldLine})
			oldLine++
		}
	}
	return lines, left == right
}

func splitLogicDiffLines(content string) []string {
	if content == "" {
		return nil
	}
	lines := strings.SplitAfter(content, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for index := range lines {
		lines[index] = strings.TrimSuffix(lines[index], "\n")
	}
	return lines
}

func diffLogicFallback(left, right []string) []LogicDiffLine {
	lines := make([]LogicDiffLine, 0, len(left)+len(right))
	for index, text := range left {
		lines = append(lines, LogicDiffLine{Kind: LogicDiffRemoved, Text: text, OldLine: index + 1})
	}
	for index, text := range right {
		lines = append(lines, LogicDiffLine{Kind: LogicDiffAdded, Text: text, NewLine: index + 1})
	}
	return lines
}
