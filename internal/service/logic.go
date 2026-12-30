package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/sahilm/fuzzy"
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

// LogicDefinitionOrigin is one top-level definition found in a logic source,
// with the layer and file it was found in and whether it wins its name after
// the layers are applied.
type LogicDefinitionOrigin struct {
	Name   string
	Kind   string // "defn", "def", or "defmac"
	Layer  logic.Layer
	File   string
	Line   int
	Winner bool
}

// LogicDefinitions lists the top-level definitions of every logic source in
// load order — built-in, personal, and project layers, files sorted by name
// within a layer, source order within a file — and marks the occurrence that
// wins its name: the last occurrence in load order, so a definition in a
// higher layer overrides the same name from a lower layer. The result is
// deterministic.
func (s *Service) LogicDefinitions() []LogicDefinitionOrigin {
	report := s.LogicSources()
	var origins []LogicDefinitionOrigin
	winner := make(map[string]int)
	for _, group := range report.Groups {
		for _, file := range group.Files {
			for _, definition := range logic.ScanDefinitions(file.Content) {
				if previous, ok := winner[definition.Name]; ok {
					origins[previous].Winner = false
				}
				origins = append(origins, LogicDefinitionOrigin{
					Name:   definition.Name,
					Kind:   definition.Kind,
					Layer:  group.Layer,
					File:   file.Name,
					Line:   definition.Line,
					Winner: true,
				})
				winner[definition.Name] = len(origins) - 1
			}
		}
	}
	return origins
}

// LogicDefinitionByName resolves the active winning origin of one definition
// after all layers are applied.
func (s *Service) LogicDefinitionByName(name string) (LogicDefinitionOrigin, bool) {
	for _, origin := range s.LogicDefinitions() {
		if origin.Name == name && origin.Winner {
			return origin, true
		}
	}
	return LogicDefinitionOrigin{}, false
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

// SaveLogicSource writes a logic source file of the given writable layer —
// the personal layer in the XDG config directory or the project layer in
// .tasking/logic — with the given content, creating the layer directory
// when needed. The built-in layer is read-only. expected optionally pins
// the last seen version; a mismatch reports a version conflict instead of
// overwriting external edits. The new file version is returned for the next
// save. Invalid source text is rejected before any file write.
func (s *Service) SaveLogicSource(layer logic.Layer, name, content string, expected *storage.Version) (storage.Version, error) {
	if err := validateLogicSourceName(name); err != nil {
		return storage.Version{}, err
	}
	if err := logic.ValidateSourceSize(content); err != nil {
		return storage.Version{}, err
	}
	var directory string
	switch layer {
	case logic.LayerPersonal:
		directory = logic.DefaultPersonalDir()
	case logic.LayerProject:
		directory = filepath.Join(s.root, storage.ProjectDirName, storage.LogicDirName)
	default:
		return storage.Version{}, fmt.Errorf("logic: layer %s is not writable", layer)
	}
	path := filepath.Join(directory, name)
	if expected != nil {
		current, external, err := storage.ReadResourceFile(path)
		if err != nil {
			return storage.Version{}, err
		}
		if current != *expected {
			return storage.Version{}, &storage.ResourceConflict{Path: path, Expected: *expected, External: current, Content: external}
		}
	}
	if report := s.ValidateLogicContent(layer, name, content); !report.Valid {
		return storage.Version{}, &LogicValidationError{Issue: *report.Issue}
	}
	if _, err := storage.WriteFileAtomic(path, []byte(content), expected); err != nil {
		return storage.Version{}, err
	}
	s.refreshLogicDiagnostics()
	return storage.FileVersion(path)
}

// CopyLogicSource copies a source file to a higher-priority writable layer:
// built-in to personal or project, and personal to project. The copy is
// create-only and preserves the source content exactly.
func (s *Service) CopyLogicSource(source, target logic.Layer, name string) (storage.Version, error) {
	if err := validateLogicSourceName(name); err != nil {
		return storage.Version{}, err
	}
	if err := validateLogicCopyLayers(source, target); err != nil {
		return storage.Version{}, err
	}
	return s.copyLogicSource(source, target, name)
}

// CopyLogicDefinition copies the active form of one definition to a higher
// layer. The target file keeps its existing content and the operation is
// create-only for the definition name within the target layer.
func (s *Service) CopyLogicDefinition(source, target logic.Layer, name string) (storage.Version, error) {
	if name == "" {
		return storage.Version{}, fmt.Errorf("logic: definition name is required")
	}
	if err := validateLogicCopyLayers(source, target); err != nil {
		return storage.Version{}, err
	}
	var origin LogicDefinitionOrigin
	var content string
	for _, candidate := range s.LogicDefinitions() {
		if candidate.Layer == source && candidate.Name == name {
			origin = candidate
		}
	}
	if origin.Name == "" {
		return storage.Version{}, fmt.Errorf("logic: no %s definition named %q", source, name)
	}
	sourceFile, err := s.ReadLogicSource(source, origin.File)
	if err != nil {
		return storage.Version{}, err
	}
	for _, definition := range logic.ScanDefinitions(sourceFile.Content) {
		if definition.Name == name && definition.Kind == origin.Kind && definition.Line == origin.Line {
			content = logic.DefinitionContent(sourceFile.Content, definition)
		}
	}
	if content == "" {
		return storage.Version{}, fmt.Errorf("logic: cannot extract %s definition %q", source, name)
	}
	for _, candidate := range s.LogicDefinitions() {
		if candidate.Layer == target && candidate.Name == name {
			return storage.Version{}, fmt.Errorf("logic: definition %q already exists in the %s layer", name, target)
		}
	}
	var directory string
	switch target {
	case logic.LayerPersonal:
		directory = logic.DefaultPersonalDir()
	case logic.LayerProject:
		directory = filepath.Join(s.root, storage.ProjectDirName, storage.LogicDirName)
	}
	path := filepath.Join(directory, origin.File)
	expected, existing, err := storage.ReadResourceFile(path)
	if err != nil {
		return storage.Version{}, err
	}
	updated := string(existing)
	if updated != "" {
		if !strings.HasSuffix(updated, "\n") {
			updated += "\n"
		}
		updated += "\n"
	}
	updated += content
	if err := logic.ValidateSourceSize(updated); err != nil {
		return storage.Version{}, err
	}
	if _, err := storage.WriteFileAtomic(path, []byte(updated), &expected); err != nil {
		return storage.Version{}, err
	}
	s.refreshLogicDiagnostics()
	return storage.FileVersion(path)
}

// CopyLogicSourceToPersonal copies a built-in or project layer source file
// into the personal layer as a starting point for local changes. The copy
// is create-only: an existing personal file with the same name reports a
// version conflict instead of being overwritten. Copying from the personal
// layer is rejected, and the built-in layer stays read-only — the copy
// reads it but never writes back to it.
func (s *Service) CopyLogicSourceToPersonal(layer logic.Layer, name string) (storage.Version, error) {
	if err := validateLogicSourceName(name); err != nil {
		return storage.Version{}, err
	}
	if layer == logic.LayerPersonal {
		return storage.Version{}, fmt.Errorf("logic: source %q already lives in the personal layer", name)
	}
	return s.copyLogicSource(layer, logic.LayerPersonal, name)
}

func (s *Service) copyLogicSource(source, target logic.Layer, name string) (storage.Version, error) {
	content, err := s.readLogicSourceContent(source, name)
	if err != nil {
		return storage.Version{}, err
	}
	if err := logic.ValidateSourceSize(content); err != nil {
		return storage.Version{}, err
	}
	var directory string
	switch target {
	case logic.LayerPersonal:
		directory = logic.DefaultPersonalDir()
	case logic.LayerProject:
		directory = filepath.Join(s.root, storage.ProjectDirName, storage.LogicDirName)
	default:
		return storage.Version{}, fmt.Errorf("logic: layer %s is not writable", target)
	}
	path := filepath.Join(directory, name)
	missing := storage.Version{}
	if err := s.layerDefinitionConflict(target, content, name); err != nil {
		return storage.Version{}, err
	}
	if _, err := storage.WriteFileAtomic(path, []byte(content), &missing); err != nil {
		if errors.Is(err, storage.ErrVersionConflict) {
			return storage.Version{}, &LogicSourceConflictError{Layer: target, Name: name, Cause: err}
		}
		return storage.Version{}, err
	}
	s.refreshLogicDiagnostics()
	return storage.FileVersion(path)
}

// RenameLogicSource atomically renames a file within a writable layer. The
// target is create-only, so an existing name is never replaced.
// LogicSourceConflictError explains a create-only file name collision in a
// writable layer while preserving the underlying conflict for errors.Is/As.
type LogicSourceConflictError struct {
	Layer logic.Layer
	Name  string
	Cause error
}

func (e *LogicSourceConflictError) Error() string {
	return fmt.Sprintf("logic: file %q already exists in the %s layer", e.Name, e.Layer)
}

func (e *LogicSourceConflictError) Unwrap() error { return e.Cause }

func (s *Service) layerDefinitionConflict(layer logic.Layer, content, excludeFile string) error {
	incoming := logic.ScanDefinitions(content)
	if len(incoming) == 0 {
		return nil
	}
	existing := map[string]string{}
	for _, group := range s.LogicSources().Groups {
		if group.Layer != layer {
			continue
		}
		for _, file := range group.Files {
			if file.Name == excludeFile {
				continue
			}
			for _, definition := range logic.ScanDefinitions(file.Content) {
				if _, seen := existing[definition.Name]; !seen {
					existing[definition.Name] = file.Name
				}
			}
		}
	}
	for _, definition := range incoming {
		if sourceFile, ok := existing[definition.Name]; ok {
			return fmt.Errorf("logic: definition %q already exists in the %s layer (defined in file %q)", definition.Name, layer, sourceFile)
		}
	}
	return nil
}

func (s *Service) RenameLogicSource(layer logic.Layer, name, newName string) (storage.Version, error) {
	if err := validateLogicSourceName(name); err != nil {
		return storage.Version{}, err
	}
	if err := validateLogicSourceName(newName); err != nil {
		return storage.Version{}, err
	}
	if name == newName {
		return storage.Version{}, fmt.Errorf("logic: source and target names must differ")
	}
	var directory string
	switch layer {
	case logic.LayerPersonal:
		directory = logic.DefaultPersonalDir()
	case logic.LayerProject:
		directory = filepath.Join(s.root, storage.ProjectDirName, storage.LogicDirName)
	default:
		return storage.Version{}, fmt.Errorf("logic: layer %s is not writable", layer)
	}
	source := filepath.Join(directory, name)
	target := filepath.Join(directory, newName)
	if err := storage.RenameFileAtomic(source, target); err != nil {
		if errors.Is(err, storage.ErrVersionConflict) {
			return storage.Version{}, &LogicSourceConflictError{Layer: layer, Name: newName, Cause: err}
		}
		if errors.Is(err, os.ErrNotExist) {
			return storage.Version{}, fmt.Errorf("logic: no %s source named %q", layer, name)
		}
		return storage.Version{}, err
	}
	s.refreshLogicDiagnostics()
	return storage.FileVersion(target)
}

// DeleteLogicSource removes a file from a writable layer and refreshes the
// diagnostics so entries no longer refer to the deleted name.
func (s *Service) DeleteLogicSource(layer logic.Layer, name string) error {
	if err := validateLogicSourceName(name); err != nil {
		return err
	}
	var directory string
	switch layer {
	case logic.LayerPersonal:
		directory = logic.DefaultPersonalDir()
	case logic.LayerProject:
		directory = filepath.Join(s.root, storage.ProjectDirName, storage.LogicDirName)
	default:
		return fmt.Errorf("logic: layer %s is not writable", layer)
	}
	if err := storage.RemoveFileAtomic(filepath.Join(directory, name)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("logic: no %s source named %q", layer, name)
		}
		return err
	}
	s.refreshLogicDiagnostics()
	return nil
}

// ReadLogicSource returns one logic source file of any layer together with
// its content, or an error when the layer or the file does not exist. It
// serves the read interfaces (MCP, CLI): they never read the layer
// directories directly.
func (s *Service) ReadLogicSource(layer logic.Layer, name string) (LogicSourceFile, error) {
	if err := validateLogicSourceName(name); err != nil {
		return LogicSourceFile{}, err
	}
	for _, group := range s.LogicSources().Groups {
		if group.Layer != layer {
			continue
		}
		for _, file := range group.Files {
			if file.Name == name {
				return file, nil
			}
		}
	}
	return LogicSourceFile{}, fmt.Errorf("logic: no %s source named %q", layer, name)
}

type LogicFileMatch struct {
	File  LogicSourceFile
	Score int
}

// SearchLogicFiles fuzzy-matches file names across every layer. An empty
// pattern returns all files in load order; otherwise higher scores come first,
// with layer and file name as deterministic tie-breakers.
func (s *Service) SearchLogicFiles(pattern string) []LogicFileMatch {
	var files []LogicSourceFile
	names := []string{}
	for _, group := range s.LogicSources().Groups {
		for _, file := range group.Files {
			files = append(files, file)
			names = append(names, file.Name)
		}
	}
	if pattern == "" {
		matches := make([]LogicFileMatch, len(files))
		for index, file := range files {
			matches[index] = LogicFileMatch{File: file}
		}
		return matches
	}
	ranked := fuzzy.Find(pattern, names)
	matches := make([]LogicFileMatch, len(ranked))
	for index, match := range ranked {
		matches[index] = LogicFileMatch{File: files[match.Index], Score: match.Score}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score > matches[j].Score
		}
		if matches[i].File.Layer != matches[j].File.Layer {
			return matches[i].File.Layer < matches[j].File.Layer
		}
		return matches[i].File.Name < matches[j].File.Name
	})
	return matches
}

// LogicMatch is one occurrence of a search query in a logic source: the
// layer and file it was found in, the 1-based line and byte column of the
// match, and the full matching line as the context.
type LogicMatch struct {
	Layer  logic.Layer
	File   string
	Line   int
	Column int
	Text   string
}

// SearchLogicSources finds the occurrences of the query in every loaded
// logic source — the search runs over the in-memory layer sources, with no
// disk index. The match is a case-insensitive substring. The result order
// is deterministic: layers from lowest to highest priority, files sorted by
// name within a layer, lines top to bottom. An empty query yields no
// matches.
func (s *Service) SearchLogicSources(query string) []LogicMatch {
	if query == "" {
		return nil
	}
	needle := strings.ToLower(query)
	report := s.LogicSources()
	var matches []LogicMatch
	for _, group := range report.Groups {
		for _, file := range group.Files {
			matches = append(matches, searchLogicSource(group.Layer, file, needle)...)
		}
	}
	return matches
}

// SearchLogicDefinitions finds top-level definitions and hook points whose
// names contain the query case-insensitively. Matches point at the definition
// form rather than at usages or comments and retain deterministic load order.
func (s *Service) SearchLogicDefinitions(query string) []LogicMatch {
	if query == "" {
		return nil
	}
	needle := strings.ToLower(query)
	var matches []LogicMatch
	for _, group := range s.LogicSources().Groups {
		for _, file := range group.Files {
			lines := strings.Split(file.Content, "\n")
			for _, definition := range logic.ScanDefinitions(file.Content) {
				if !strings.Contains(strings.ToLower(definition.Name), needle) {
					continue
				}
				text := lines[definition.Line-1]
				column := strings.Index(text, definition.Name) + 1
				if column == 0 {
					column = 1
				}
				matches = append(matches, LogicMatch{
					Layer: group.Layer, File: file.Name, Line: definition.Line,
					Column: column, Text: text,
				})
			}
		}
	}
	return matches
}

// searchLogicSource scans one source line by line for the lower-cased
// needle, reporting every occurrence.
func searchLogicSource(layer logic.Layer, file LogicSourceFile, needle string) []LogicMatch {
	var matches []LogicMatch
	for lineIndex, line := range strings.Split(file.Content, "\n") {
		lowered := strings.ToLower(line)
		for offset := 0; ; {
			found := strings.Index(lowered[offset:], needle)
			if found < 0 {
				break
			}
			matches = append(matches, LogicMatch{
				Layer:  layer,
				File:   file.Name,
				Line:   lineIndex + 1,
				Column: offset + found + 1,
				Text:   line,
			})
			offset += found + len(needle)
		}
	}
	return matches
}

// CreateLogicSource writes a new logic source file with the given content
// in the given writable layer — the personal layer in the XDG config
// directory or the project layer in .tasking/logic. The built-in layer is
// read-only. The write is create-only: an existing file with the same name
// reports a version conflict instead of being overwritten. The new file
// version is returned for the next save.
func (s *Service) CreateLogicSource(layer logic.Layer, name, content string) (storage.Version, error) {
	if err := validateLogicSourceName(name); err != nil {
		return storage.Version{}, err
	}
	var directory string
	switch layer {
	case logic.LayerPersonal:
		directory = logic.DefaultPersonalDir()
	case logic.LayerProject:
		directory = filepath.Join(s.root, storage.ProjectDirName, storage.LogicDirName)
	default:
		return storage.Version{}, fmt.Errorf("logic: layer %s is not writable", layer)
	}
	path := filepath.Join(directory, name)
	missing := storage.Version{}
	current, external, err := storage.ReadResourceFile(path)
	if err != nil {
		return storage.Version{}, err
	}
	if current.Exists {
		return storage.Version{}, &LogicSourceConflictError{Layer: layer, Name: name, Cause: &storage.ResourceConflict{Path: path, Expected: missing, External: current, Content: external}}
	}
	if report := s.ValidateLogicContent(layer, name, content); !report.Valid {
		return storage.Version{}, &LogicValidationError{Issue: *report.Issue}
	}
	if err := s.layerDefinitionConflict(layer, content, name); err != nil {
		return storage.Version{}, err
	}
	if _, err := storage.WriteFileAtomic(path, []byte(content), &missing); err != nil {
		if errors.Is(err, storage.ErrVersionConflict) {
			return storage.Version{}, &LogicSourceConflictError{Layer: layer, Name: name, Cause: err}
		}
		return storage.Version{}, err
	}
	s.refreshLogicDiagnostics()
	return storage.FileVersion(path)
}

// readLogicSourceContent reads one source file from a layer.
func (s *Service) readLogicSourceContent(layer logic.Layer, name string) (string, error) {
	switch layer {
	case logic.LayerBuiltin:
		for _, source := range logic.BuiltinSources() {
			if source.Name == name {
				return source.Content, nil
			}
		}
		return "", fmt.Errorf("logic: no built-in source named %q", name)
	case logic.LayerPersonal:
		data, err := os.ReadFile(filepath.Join(logic.DefaultPersonalDir(), name))
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("logic: no personal source named %q", name)
		}
		if err != nil {
			return "", err
		}
		return string(data), nil
	case logic.LayerProject:
		data, err := os.ReadFile(filepath.Join(s.root, storage.ProjectDirName, storage.LogicDirName, name))
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("logic: no project source named %q", name)
		}
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
	return "", fmt.Errorf("logic: layer %s is not readable", layer)
}

func validateLogicCopyLayers(source, target logic.Layer) error {
	allowed := source == logic.LayerBuiltin && (target == logic.LayerPersonal || target == logic.LayerProject) ||
		source == logic.LayerPersonal && target == logic.LayerProject
	if !allowed {
		return fmt.Errorf("logic: cannot copy source from %s to %s", source, target)
	}
	return nil
}

// validateLogicSourceName accepts only plain .lisp file names: the layer
// loaders discover exactly those, and path separators would escape the
// layer directory.
func validateLogicSourceName(name string) error {
	if name == "" || filepath.Base(name) != name || strings.ContainsAny(name, `/\`) || !strings.HasSuffix(name, ".lisp") {
		return fmt.Errorf("logic: invalid source file name %q", name)
	}
	return nil
}
