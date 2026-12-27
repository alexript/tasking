package service

import (
	"path/filepath"
	"strings"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
)

// LogicSourceFile is one logic source file of one layer, with the content
// as read from disk (or embedded, for the built-in layer).
type LogicSourceFile struct {
	Layer     logic.Layer
	Name      string
	Content   string
	LineCount int
}

// LogicSourceGroup lists the source files of one layer. Layers without any
// sources yield an empty Files slice, so the group stays visible.
type LogicSourceGroup struct {
	Layer logic.Layer
	Files []LogicSourceFile
}

// LogicSourceReport is the read-only listing of the logic sources behind
// the current project: the files of every layer plus the load issues found
// while reading the layer directories.
type LogicSourceReport struct {
	Groups []LogicSourceGroup
	Issues []logic.LoadIssue
}

// LogicSources lists the business-logic sources of all layers through the
// logic package, without evaluating them. The report is deterministic:
// groups run from the built-in layer through the personal and project
// layers, files are sorted by name within each layer, and missing layers
// contribute an empty group instead of an error. Load issues (an
// unreadable layer directory, reported by layer and message) are returned
// alongside the listing for the diagnostics views.
func (s *Service) LogicSources() LogicSourceReport {
	sources, issues := logic.ListSources(logic.SourcesOptions{
		PersonalDir: logic.DefaultPersonalDir(),
		ProjectDir:  filepath.Join(s.root, storage.ProjectDirName, storage.LogicDirName),
	})
	report := LogicSourceReport{Issues: issues}
	report.Groups = make([]LogicSourceGroup, 0, 3)
	for _, layer := range []logic.Layer{logic.LayerBuiltin, logic.LayerPersonal, logic.LayerProject} {
		group := LogicSourceGroup{Layer: layer, Files: []LogicSourceFile{}}
		for _, source := range sources {
			if source.Layer != layer {
				continue
			}
			group.Files = append(group.Files, LogicSourceFile{
				Layer:     layer,
				Name:      source.Name,
				Content:   source.Content,
				LineCount: countLines(source.Content),
			})
		}
		report.Groups = append(report.Groups, group)
	}
	return report
}

// countLines counts the content lines the way an editor reports them: a
// trailing newline does not start a new line.
func countLines(content string) int {
	if content == "" {
		return 0
	}
	lines := strings.Count(content, "\n")
	if !strings.HasSuffix(content, "\n") {
		lines++
	}
	return lines
}
