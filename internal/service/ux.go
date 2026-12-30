package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
)

var managedUXResourceRoots = []string{
	".tasking/ux/personas",
	".tasking/ux/scenarios",
	".tasking/ux/baselines",
	".tasking/ux/archive",
	".agents/skills/ux-researcher",
}

type UXResourceInput struct {
	Path            string
	Content         []byte
	ExpectedVersion *storage.Version
	Binary          bool
}

type UXResourceSnapshot struct {
	Path    string
	Content []byte
	Version storage.Version
}

type UXResourceSummary struct {
	Path     string
	Kind     ux.ResourceKind
	ID       string
	Type     ux.FileType
	Archived bool
}

func ManagedUXResourceRoots() []string {
	return append([]string(nil), managedUXResourceRoots...)
}

func (s *Service) WriteUXResources(ctx context.Context, resources []UXResourceInput) error {
	return s.writeUXResources(ctx, "ux.update", resources, false)
}

func (s *Service) ForceWriteUXResources(ctx context.Context, resources []UXResourceInput) error {
	return s.writeUXResources(ctx, "ux.update", resources, true)
}

func (s *Service) ReadUXResource(name string) (UXResourceSnapshot, error) {
	resolved, err := managedUXResourcePath(s.root, name)
	if err != nil {
		return UXResourceSnapshot{}, err
	}
	resolved, err = storage.ResolveManagedResourcePath(s.root, resolved)
	if err != nil {
		return UXResourceSnapshot{}, fmt.Errorf("read UX resource %q: %w", name, err)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	version, content, err := storage.ReadResourceFile(resolved)
	if err != nil {
		return UXResourceSnapshot{}, fmt.Errorf("read UX resource %q: %w", name, err)
	}
	return UXResourceSnapshot{Path: name, Content: content, Version: version}, nil
}

func (s *Service) writeUXResources(ctx context.Context, operation string, resources []UXResourceInput, force bool) error {
	if len(resources) == 0 {
		return nil
	}
	paths := make([]string, len(resources))
	seen := make(map[string]struct{}, len(resources))
	for index, resource := range resources {
		resolved, err := managedUXResourcePath(s.root, resource.Path)
		if err != nil {
			return err
		}
		if _, exists := seen[resource.Path]; exists {
			return fmt.Errorf("duplicate UX resource path %q", resource.Path)
		}
		seen[resource.Path] = struct{}{}
		if ux.ResourceFileType(resource.Content) == ux.FileTypeBinary && !resource.Binary {
			return fmt.Errorf("resource %q contains binary data and must be marked as binary", resource.Path)
		}
		paths[index] = resolved
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return err
	}
	if err := s.validateScenarioWrites(paths, resources); err != nil {
		return err
	}
	if err := s.validateSkillWrites(resources); err != nil {
		return err
	}
	writes := make([]storage.ManagedResourceWrite, len(resources))
	for index, input := range resources {
		expected := input.ExpectedVersion
		if force {
			expected = nil
		}
		writes[index] = storage.ManagedResourceWrite{Path: paths[index], Content: input.Content, ExpectedVersion: expected}
	}
	written, err := storage.WriteManagedResourceBatch(s.root, writes)
	if err != nil {
		return mapResourceConflictPaths(err, paths, resources)
	}
	changes := storage.ChangeSet{Operation: operation}
	for _, resource := range written {
		if err := changes.Add(resource); err != nil {
			return err
		}
	}
	_, err = s.writes.Commit(ctx, changes)
	return err
}

func (s *Service) validateScenarioWrites(paths []string, resources []UXResourceInput) error {
	for index, resource := range resources {
		kind, ok := ux.ResourceKindForPath(resource.Path)
		if !ok || kind != ux.ResourceScenario {
			continue
		}
		next, err := ux.ParseResource[ux.Scenario](resource.Path, bytes.NewReader(resource.Content))
		if err != nil {
			return fmt.Errorf("scenario %q: %w", resource.Path, err)
		}
		if err := next.Validate(); err != nil {
			return fmt.Errorf("scenario %q: %w", resource.Path, err)
		}
		previous, err := os.ReadFile(paths[index])
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("read scenario %q: %w", resource.Path, err)
		}
		old, err := ux.ParseResource[ux.Scenario](resource.Path, bytes.NewReader(previous))
		if err != nil {
			continue
		}
		reasons := ux.CompareScenarios(old, next)
		if len(reasons) == 0 || next.Version > old.Version {
			continue
		}
		impact, err := ux.FindScenarioImpact(s.root, old.ID)
		if err != nil {
			return err
		}
		return &ux.ScenarioIncompatibleError{ScenarioID: old.ID, Reasons: reasons, Impact: impact}
	}
	return nil
}

type UXResourceMigration struct {
	Path    string
	Old     []byte
	New     []byte
	Version int
}

func (s *Service) MigrateUXScenario(ctx context.Context, name string, version int) (UXResourceMigration, error) {
	if kind, _ := ux.ResourceKindForPath(name); kind != ux.ResourceScenario {
		return UXResourceMigration{}, fmt.Errorf("UX resource %q is not a scenario", name)
	}
	snapshot, err := s.ReadUXResource(name)
	if err != nil {
		return UXResourceMigration{}, err
	}
	if !snapshot.Version.Exists {
		return UXResourceMigration{}, fmt.Errorf("UX resource %q does not exist", name)
	}
	migrated, err := ux.MigrateScenarioContent(snapshot.Content, version)
	if err != nil {
		return UXResourceMigration{}, err
	}
	input := UXResourceInput{Path: name, Content: migrated, ExpectedVersion: &snapshot.Version}
	if err := s.writeUXResources(ctx, "ux.migrate", []UXResourceInput{input}, false); err != nil {
		return UXResourceMigration{}, err
	}
	return UXResourceMigration{Path: name, Old: snapshot.Content, New: migrated, Version: version}, nil
}

func (s *Service) UXScenarioImpact(scenarioID string) (ux.ScenarioImpact, error) {
	return ux.FindScenarioImpact(s.root, scenarioID)
}

func mapResourceConflictPaths(err error, paths []string, resources []UXResourceInput) error {
	relative := make(map[string]string, len(paths))
	for index, path := range paths {
		relative[path] = resources[index].Path
	}
	var conflicts *storage.ResourceConflicts
	if errors.As(err, &conflicts) {
		for _, conflict := range conflicts.Conflicts {
			if name, ok := relative[conflict.Path]; ok {
				conflict.Path = name
			}
		}
		return err
	}
	var conflict *storage.ResourceConflict
	if errors.As(err, &conflict) {
		if name, ok := relative[conflict.Path]; ok {
			conflict.Path = name
		}
	}
	return err
}

func (s *Service) ListUXResources(includeArchived bool) []UXResourceSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	summaries := []UXResourceSummary{}
	for _, root := range managedUXResourceRoots {
		directory := filepath.Join(s.root, filepath.FromSlash(root))
		_ = filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !entry.Type().IsRegular() {
				return nil
			}
			relative, err := filepath.Rel(s.root, path)
			if err != nil {
				return nil
			}
			name := filepath.ToSlash(relative)
			kind, ok := ux.ResourceKindForPath(name)
			if !ok {
				return nil
			}
			summary := UXResourceSummary{Path: name, Kind: kind, Archived: strings.HasPrefix(name, ux.ArchiveRoot+"/")}
			content, err := os.ReadFile(path)
			if err == nil {
				summary.Type = ux.ResourceFileType(content)
				if kind == ux.ResourcePersona || kind == ux.ResourceScenario {
					if id, err := ux.ResourceID(name, content); err == nil {
						summary.ID = id
					}
				}
			}
			summaries = append(summaries, summary)
			return nil
		})
	}
	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].Kind != summaries[j].Kind {
			return summaries[i].Kind < summaries[j].Kind
		}
		return summaries[i].Path < summaries[j].Path
	})
	if includeArchived {
		return summaries
	}
	active := make([]UXResourceSummary, 0, len(summaries))
	for _, summary := range summaries {
		if !summary.Archived {
			active = append(active, summary)
		}
	}
	return active
}

func (s *Service) CreateUXResource(ctx context.Context, name string, content []byte) error {
	missing := storage.Version{}
	return s.writeUXResources(ctx, "ux.create", []UXResourceInput{{Path: name, Content: content, ExpectedVersion: &missing}}, false)
}

func (s *Service) DuplicateUXResource(ctx context.Context, name string) (UXResourceSnapshot, error) {
	original, err := s.ReadUXResource(name)
	if err != nil {
		return UXResourceSnapshot{}, err
	}
	if err := ux.ValidateResourceYAML(name, original.Content); err != nil {
		return UXResourceSnapshot{}, err
	}
	newName, newContent, err := s.duplicateResource(name, original.Content)
	if err != nil {
		return UXResourceSnapshot{}, err
	}
	if err := s.CreateUXResource(ctx, newName, newContent); err != nil {
		return UXResourceSnapshot{}, err
	}
	version, err := storage.FileVersion(filepath.Join(s.root, filepath.FromSlash(newName)))
	if err != nil {
		return UXResourceSnapshot{}, err
	}
	return UXResourceSnapshot{Path: newName, Content: newContent, Version: version}, nil
}

func (s *Service) duplicateResource(name string, content []byte) (string, []byte, error) {
	kind, _ := ux.ResourceKindForPath(name)
	switch kind {
	case ux.ResourcePersona:
		newContent, newID, err := ux.DuplicatePersonaYAML(content, s.takenResourceIDs(ux.ResourcePersona))
		if err != nil {
			return "", nil, err
		}
		return ".tasking/ux/personas/" + newID + ".yaml", newContent, nil
	case ux.ResourceScenario:
		newContent, newID, err := ux.DuplicateScenarioYAML(content, s.takenResourceIDs(ux.ResourceScenario))
		if err != nil {
			return "", nil, err
		}
		return ".tasking/ux/scenarios/" + newID + ".yaml", newContent, nil
	default:
		newName, err := duplicateResourceFileName(name, s.takenResourcePaths())
		if err != nil {
			return "", nil, err
		}
		return newName, append([]byte(nil), content...), nil
	}
}

func (s *Service) takenResourceIDs(kind ux.ResourceKind) func(string) bool {
	taken := map[string]bool{}
	for _, summary := range s.ListUXResources(true) {
		if summary.Kind == kind {
			taken[summary.ID] = true
		}
	}
	return func(id string) bool { return taken[id] }
}

func (s *Service) takenResourcePaths() func(string) bool {
	taken := map[string]bool{}
	for _, summary := range s.ListUXResources(true) {
		taken[summary.Path] = true
	}
	return func(candidate string) bool { return taken[candidate] }
}

func duplicateResourceFileName(name string, taken func(string) bool) (string, error) {
	directory := path.Dir(name)
	extension := path.Ext(name)
	stem := strings.TrimSuffix(path.Base(name), extension)
	for _, candidate := range []string{stem + "-copy", stem + "-copy-2", stem + "-copy-3"} {
		candidateName := directory + "/" + candidate + extension
		if !taken(candidateName) {
			return candidateName, nil
		}
	}
	generated, err := ux.NewResourceID(stem)
	if err != nil {
		return "", err
	}
	return directory + "/" + generated + extension, nil
}

func (s *Service) ArchiveUXResource(ctx context.Context, name string) error {
	if _, ok := ux.ResourceKindForPath(name); !ok {
		return fmt.Errorf("UX resource path %q is outside managed project roots", name)
	}
	if strings.HasPrefix(name, ux.ArchiveRoot+"/") {
		return fmt.Errorf("resource %q is already archived", name)
	}
	if kind, _ := ux.ResourceKindForPath(name); kind == ux.ResourceBaseline {
		return fmt.Errorf("baseline %q is a generated artifact and cannot be archived", name)
	}
	archived, err := ux.ArchiveResourcePath(name)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return err
	}
	originalPath, err := storage.ResolveManagedResourcePath(s.root, filepath.Join(s.root, filepath.FromSlash(name)))
	if err != nil {
		return fmt.Errorf("read UX resource %q: %w", name, err)
	}
	_, content, err := storage.ReadResourceFile(originalPath)
	if err != nil {
		return fmt.Errorf("read UX resource %q: %w", name, err)
	}
	if content == nil {
		return fmt.Errorf("UX resource %q does not exist", name)
	}
	archivedPath := filepath.Join(s.root, filepath.FromSlash(archived))
	if existing, err := storage.FileVersion(archivedPath); err != nil {
		return err
	} else if existing.Exists {
		return fmt.Errorf("%w: %s", storage.ErrVersionConflict, archived)
	}
	added, _, err := storage.WriteResourceAtomic(s.root, archivedPath, content, nil)
	if err != nil {
		return err
	}
	if err := os.Remove(originalPath); err != nil {
		return fmt.Errorf("remove UX resource %q: %w", name, err)
	}
	removed, err := storage.RemovedResourceChange(s.root, originalPath)
	if err != nil {
		return err
	}
	changes := storage.ChangeSet{Operation: "ux.archive"}
	if err := changes.Add(added); err != nil {
		return err
	}
	if err := changes.Add(removed); err != nil {
		return err
	}
	_, err = s.writes.Commit(ctx, changes)
	return err
}

func (s *Service) RestoreUXResource(ctx context.Context, archived string) (string, error) {
	restored, err := ux.RestoreResourcePath(archived)
	if err != nil {
		return "", err
	}
	if kind, _ := ux.ResourceKindForPath(restored); kind == ux.ResourceBaseline {
		return "", fmt.Errorf("baseline %q is a generated artifact and cannot be restored", restored)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return "", err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return "", err
	}
	archivedPath, err := storage.ResolveManagedResourcePath(s.root, filepath.Join(s.root, filepath.FromSlash(archived)))
	if err != nil {
		return "", fmt.Errorf("read archived resource %q: %w", archived, err)
	}
	_, content, err := storage.ReadResourceFile(archivedPath)
	if err != nil {
		return "", fmt.Errorf("read archived resource %q: %w", archived, err)
	}
	if content == nil {
		return "", fmt.Errorf("archived resource %q does not exist", archived)
	}
	restoredPath := filepath.Join(s.root, filepath.FromSlash(restored))
	if existing, err := storage.FileVersion(restoredPath); err != nil {
		return "", err
	} else if existing.Exists {
		return "", fmt.Errorf("%w: %s", storage.ErrVersionConflict, restored)
	}
	added, _, err := storage.WriteResourceAtomic(s.root, restoredPath, content, nil)
	if err != nil {
		return "", err
	}
	if err := os.Remove(archivedPath); err != nil {
		return "", fmt.Errorf("remove archived resource %q: %w", archived, err)
	}
	removed, err := storage.RemovedResourceChange(s.root, archivedPath)
	if err != nil {
		return "", err
	}
	changes := storage.ChangeSet{Operation: "ux.restore"}
	if err := changes.Add(added); err != nil {
		return "", err
	}
	if err := changes.Add(removed); err != nil {
		return "", err
	}
	_, err = s.writes.Commit(ctx, changes)
	return restored, err
}

type uxBaselineSavePolicy struct {
	allowReplayReport bool
}

// UXBaselineOption adjusts optional baseline-save policies. Without options
// only passing, non-replay reports can become baselines.
type UXBaselineOption func(*uxBaselineSavePolicy)

// AllowUXBaselineReplayReport explicitly permits saving a replay report as a
// baseline source despite the risk of accumulating rebound click coordinates.
func AllowUXBaselineReplayReport() UXBaselineOption {
	return func(p *uxBaselineSavePolicy) {
		p.allowReplayReport = true
	}
}

func uxBaselinePolicy(options []UXBaselineOption) uxBaselineSavePolicy {
	policy := uxBaselineSavePolicy{}
	for _, option := range options {
		if option != nil {
			option(&policy)
		}
	}
	return policy
}

// UXBaselineGoalError reports that the source report did not achieve its
// scenario goal or left success criteria unachieved.
type UXBaselineGoalError struct {
	ReportID       string
	GoalAchieved   bool
	FailedCriteria []string
}

func (e *UXBaselineGoalError) Error() string {
	if len(e.FailedCriteria) > 0 {
		return fmt.Sprintf("report %s cannot become a baseline: goal_achieved=%t with failed criteria: %s; record a fresh run that achieves every success criterion",
			e.ReportID, e.GoalAchieved, strings.Join(e.FailedCriteria, ", "))
	}
	return fmt.Sprintf("report %s cannot become a baseline: goal_achieved=false; record a fresh run with goal_achieved=true", e.ReportID)
}

// UXBaselineReplayReportError reports that the source report is itself a
// replay and needs an explicit opt-in to become a baseline.
type UXBaselineReplayReportError struct {
	ReportID         string
	ReplayOfReportID string
}

func (e *UXBaselineReplayReportError) Error() string {
	return fmt.Sprintf("report %s cannot become a baseline: it is a replay of %s and repeated re-saving drifts rebound click coordinates; record a fresh interactive run or pass allow_replay_report=true to accept this replay",
		e.ReportID, e.ReplayOfReportID)
}

func validateUXBaselineReportPolicy(report ux.Report, allowReplay bool) error {
	if report.EndReason != "finished" {
		return &UXReportUnfinishedError{ReportID: report.ID, EndReason: report.EndReason}
	}
	failed := make([]string, 0)
	for _, criterion := range report.Criteria {
		if !criterion.Achieved {
			failed = append(failed, criterion.CriterionID)
		}
	}
	if !report.GoalAchieved || len(failed) > 0 {
		return &UXBaselineGoalError{ReportID: report.ID, GoalAchieved: report.GoalAchieved, FailedCriteria: failed}
	}
	if report.ReplayOfReportID != "" && !allowReplay {
		return &UXBaselineReplayReportError{ReportID: report.ID, ReplayOfReportID: report.ReplayOfReportID}
	}
	return nil
}

func (s *Service) SaveUXBaseline(ctx context.Context, name, reportID string, copySnapshots bool, opts ...UXBaselineOption) (ux.BaselinePaths, error) {
	if _, err := ux.BaselineResourcePath(name, ".json"); err != nil {
		return ux.BaselinePaths{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return ux.BaselinePaths{}, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return ux.BaselinePaths{}, err
	}
	report, err := ux.NewStore(s.root).Load(reportID)
	if err != nil {
		return ux.BaselinePaths{}, err
	}
	if err := validateUXBaselineReportPolicy(report, uxBaselinePolicy(opts).allowReplayReport); err != nil {
		return ux.BaselinePaths{}, err
	}
	paths, changes, err := ux.NewBaselineStore(s.root).SaveResource(name, reportID, copySnapshots)
	if err != nil {
		return ux.BaselinePaths{}, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return paths, err
	}
	return paths, nil
}

// UXBaselineExistsError reports that a baseline with the stable name is
// already saved; creation must not overwrite an existing baseline.
type UXBaselineExistsError struct {
	Name string
}

func (e *UXBaselineExistsError) Error() string {
	return fmt.Sprintf("baseline %q already exists", e.Name)
}

// UXReportUnfinishedError reports that the source report ended without a
// completed session and cannot become a baseline.
type UXReportUnfinishedError struct {
	ReportID  string
	EndReason string
}

func (e *UXReportUnfinishedError) Error() string {
	return fmt.Sprintf("report %s did not finish: %s", e.ReportID, e.EndReason)
}

// UXBaselineSourceError reports that the source report is incompatible with
// the project, for example because its persona or scenario is missing.
type UXBaselineSourceError struct {
	ReportID string
	Cause    error
}

func (e *UXBaselineSourceError) Error() string {
	return fmt.Sprintf("report %s cannot become a baseline: %v", e.ReportID, e.Cause)
}

func (e *UXBaselineSourceError) Unwrap() error {
	return e.Cause
}

// ListUXReports enumerates the reports stored in the XDG runs directory,
// including the ones that cannot be loaded so callers can show why.
func (s *Service) ListUXReports() []ux.ListedReport {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return ux.NewStore(s.root).ListReports()
}

// UXReferences builds the reference index between UX resources from the saved
// baselines and the report history. Baselines whose files cannot be loaded are
// skipped; reports that cannot be read are excluded by the index builder.
func (s *Service) UXReferences() (*ux.References, error) {
	sources := []ux.BaselineSource{}
	for _, summary := range s.ListUXResources(false) {
		if summary.Kind != ux.ResourceBaseline || path.Ext(summary.Path) != ".json" {
			continue
		}
		name := strings.TrimSuffix(path.Base(summary.Path), path.Ext(summary.Path))
		baseline, err := ux.NewBaselineStore(s.root).Load(name)
		if err != nil {
			continue
		}
		sources = append(sources, ux.BaselineSource{Name: name, Path: summary.Path, Baseline: baseline})
	}
	return ux.BuildReferences(sources, s.ListUXReports()), nil
}

// UXBaselineExists reports whether a baseline with the stable name is saved.
func (s *Service) UXBaselineExists(name string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return ux.NewBaselineStore(s.root).Exists(name)
}

// CreateUXBaseline saves a finished, compatible report as a new baseline.
// Unlike SaveUXBaseline it refuses existing names so the TUI creation flow
// never overwrites a baseline silently.
func (s *Service) CreateUXBaseline(ctx context.Context, name, reportID string, copySnapshots bool, opts ...UXBaselineOption) (ux.BaselinePaths, error) {
	if _, err := ux.BaselineResourcePath(name, ".json"); err != nil {
		return ux.BaselinePaths{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return ux.BaselinePaths{}, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return ux.BaselinePaths{}, err
	}
	if ux.NewBaselineStore(s.root).Exists(name) {
		return ux.BaselinePaths{}, &UXBaselineExistsError{Name: name}
	}
	report, err := ux.NewStore(s.root).Load(reportID)
	if err != nil {
		return ux.BaselinePaths{}, &UXBaselineSourceError{ReportID: reportID, Cause: err}
	}
	if err := s.validateUXBaselineSource(report, uxBaselinePolicy(opts).allowReplayReport); err != nil {
		return ux.BaselinePaths{}, err
	}
	paths, changes, err := ux.NewBaselineStore(s.root).SaveResource(name, reportID, copySnapshots)
	if err != nil {
		return ux.BaselinePaths{}, err
	}
	if _, err := s.writes.Commit(ctx, changes); err != nil {
		return paths, err
	}
	return paths, nil
}

// UXBaselineMissingError reports that the baseline to update does not exist.
type UXBaselineMissingError struct {
	Name string
}

func (e *UXBaselineMissingError) Error() string {
	return fmt.Sprintf("baseline %q does not exist", e.Name)
}

// UXBaselineUpdateResult describes the outcome of a baseline update; Changed
// is false when the rebuilt artifacts match the stored files byte for byte.
type UXBaselineUpdateResult struct {
	Name       string
	ReportID   string
	PreviousID string
	Paths      ux.BaselinePaths
	Changed    bool
	Diff       ux.BaselineDiff
}

// PreviewUXBaselineUpdate builds the baseline a report would produce and
// diffs it against the stored baseline without touching the filesystem.
func (s *Service) PreviewUXBaselineUpdate(name, reportID string, copySnapshots bool, opts ...UXBaselineOption) (ux.BaselineDiff, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	baselines := ux.NewBaselineStore(s.root)
	if !baselines.Exists(name) {
		return ux.BaselineDiff{}, &UXBaselineMissingError{Name: name}
	}
	previous, err := baselines.Load(name)
	if err != nil {
		return ux.BaselineDiff{}, err
	}
	report, err := ux.NewStore(s.root).Load(reportID)
	if err != nil {
		return ux.BaselineDiff{}, &UXBaselineSourceError{ReportID: reportID, Cause: err}
	}
	if err := s.validateUXBaselineSource(report, uxBaselinePolicy(opts).allowReplayReport); err != nil {
		return ux.BaselineDiff{}, err
	}
	baseline, _, err := baselines.Build(name, report, copySnapshots)
	if err != nil {
		return ux.BaselineDiff{}, err
	}
	return ux.CompareBaselines(previous, baseline), nil
}

// UpdateUXBaseline replaces the stored baseline content with a rebuild from
// the given report. Unchanged content leaves the files byte-identical and
// commits nothing; changed content is written atomically against the stored
// file versions.
func (s *Service) UpdateUXBaseline(ctx context.Context, name, reportID string, copySnapshots bool, opts ...UXBaselineOption) (UXBaselineUpdateResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lock, err := s.lockProject(ctx)
	if err != nil {
		return UXBaselineUpdateResult{}, err
	}
	defer lock.Unlock()
	if err := s.reloadForWrite(); err != nil {
		return UXBaselineUpdateResult{}, err
	}
	baselines := ux.NewBaselineStore(s.root)
	if !baselines.Exists(name) {
		return UXBaselineUpdateResult{}, &UXBaselineMissingError{Name: name}
	}
	previous, err := baselines.Load(name)
	if err != nil {
		return UXBaselineUpdateResult{}, err
	}
	report, err := ux.NewStore(s.root).Load(reportID)
	if err != nil {
		return UXBaselineUpdateResult{}, &UXBaselineSourceError{ReportID: reportID, Cause: err}
	}
	if err := s.validateUXBaselineSource(report, uxBaselinePolicy(opts).allowReplayReport); err != nil {
		return UXBaselineUpdateResult{}, err
	}
	paths, baseline, changed, changes, err := baselines.UpdateResource(name, reportID, copySnapshots)
	if err != nil {
		return UXBaselineUpdateResult{}, err
	}
	result := UXBaselineUpdateResult{
		Name: name, ReportID: reportID, PreviousID: previous.SourceReportID, Paths: paths, Changed: changed,
		Diff: ux.CompareBaselines(previous, baseline),
	}
	if changed {
		if _, err := s.writes.Commit(ctx, changes); err != nil {
			return result, err
		}
	}
	return result, nil
}

func (s *Service) validateUXBaselineSource(report ux.Report, allowReplay bool) error {
	if err := validateUXBaselineReportPolicy(report, allowReplay); err != nil {
		return err
	}
	if _, err := ux.LoadScenario(s.root, report.ScenarioID); err != nil {
		return &UXBaselineSourceError{ReportID: report.ID, Cause: fmt.Errorf("scenario: %w", err)}
	}
	if _, err := ux.LoadPersona(s.root, report.PersonaID); err != nil {
		return &UXBaselineSourceError{ReportID: report.ID, Cause: fmt.Errorf("persona: %w", err)}
	}
	return nil
}

// LoadUXBaseline reads a saved baseline by its stable name, validating that
// the stored metadata matches the file name and the embedded report.
func (s *Service) LoadUXBaseline(name string) (ux.Baseline, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return ux.NewBaselineStore(s.root).Load(name)
}

func managedUXResourcePath(projectRoot, name string) (string, error) {
	if name == "" || strings.ContainsRune(name, '\x00') || strings.Contains(name, "\\") || path.IsAbs(name) || path.Clean(name) != name {
		return "", fmt.Errorf("invalid managed UX resource path %q", name)
	}
	managed := false
	for _, root := range managedUXResourceRoots {
		if strings.HasPrefix(name, root+"/") {
			managed = true
			break
		}
	}
	if !managed {
		return "", fmt.Errorf("UX resource path %q is outside managed project roots", name)
	}
	return filepath.Join(projectRoot, filepath.FromSlash(name)), nil
}
