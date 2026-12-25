package ux

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/state"
	"github.com/gofrs/flock"
)

type ReportPaths struct {
	Archive        string `json:"archive"`
	ReportJSON     string `json:"report_json"`
	ReportMarkdown string `json:"report_markdown"`
	StepsJSONL     string `json:"steps_jsonl"`
}

type Store struct {
	runsDirectory string
}

func NewStore(projectRoot string) *Store {
	return &Store{runsDirectory: state.UXRunsDirectory(projectRoot)}
}

func (s *Store) Paths(reportID string) (ReportPaths, error) {
	if !safePathComponent(reportID) {
		return ReportPaths{}, fmt.Errorf("invalid report id %q", reportID)
	}
	return ReportPaths{
		Archive:        filepath.Join(s.runsDirectory, reportID+".zip"),
		ReportJSON:     "report.json",
		ReportMarkdown: "report.md",
		StepsJSONL:     "steps.jsonl",
	}, nil
}

func (s *Store) Save(report Report) (ReportPaths, error) {
	if err := report.Validate(); err != nil {
		return ReportPaths{}, fmt.Errorf("validate report: %w", err)
	}
	if err := validateSourceEvidence(report); err != nil {
		return ReportPaths{}, err
	}
	paths, err := s.Paths(report.ID)
	if err != nil {
		return ReportPaths{}, err
	}
	if err := os.MkdirAll(s.runsDirectory, 0o755); err != nil {
		return ReportPaths{}, fmt.Errorf("create UX runs directory: %w", err)
	}
	lock, err := s.lockReport(report.ID)
	if err != nil {
		return ReportPaths{}, err
	}
	defer lock.Unlock()
	legacyDirectory := filepath.Join(s.runsDirectory, report.ID)
	if err := recoverRunDirectory(legacyDirectory); err != nil {
		return ReportPaths{}, err
	}

	canonical := report.Canonical()
	removeGeneratedEvidence(&canonical)
	files, err := buildReportFiles(canonical)
	if err != nil {
		return ReportPaths{}, err
	}
	manifest := buildArchiveManifest(report.ID, files)
	unchanged, err := archiveMatchesManifest(paths.Archive, manifest)
	if err != nil {
		return ReportPaths{}, err
	}
	legacyExists := false
	if _, err := os.Lstat(legacyDirectory); err == nil {
		legacyExists = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return ReportPaths{}, fmt.Errorf("stat legacy report directory: %w", err)
	}
	if unchanged && !legacyExists {
		return paths, nil
	}
	if !unchanged {
		if _, err := writeReportArchive(s.runsDirectory, report.ID, files); err != nil {
			return ReportPaths{}, err
		}
	}
	if legacyExists {
		if err := removeLegacyReportDirectory(legacyDirectory); err != nil {
			return ReportPaths{}, err
		}
	}
	return paths, nil
}

// buildReportFiles embeds generated evidence into the canonical report,
// re-validates it, and returns the full set of archive files keyed by their
// path inside the report archive.
func buildReportFiles(report Report) (map[string][]byte, error) {
	snapshots, err := snapshotArtifacts(report)
	if err != nil {
		return nil, err
	}
	stepsData, err := encodeSteps(report.Steps)
	if err != nil {
		return nil, fmt.Errorf("encode steps: %w", err)
	}
	eventsData, err := encodeEvents(report.Events)
	if err != nil {
		return nil, fmt.Errorf("encode events: %w", err)
	}
	addArtifactEvidence(&report, snapshots, stepsData, eventsData)
	report = report.Canonical()
	if err := report.Validate(); err != nil {
		return nil, fmt.Errorf("validate report artifacts: %w", err)
	}
	files := map[string][]byte{
		"steps.jsonl":  stepsData,
		"events.jsonl": eventsData,
		"report.md":    renderReportMarkdown(report),
	}
	for _, artifact := range snapshots {
		files[artifact.path] = artifact.data
	}
	reportData, err := marshalReportJSON(report)
	if err != nil {
		return nil, fmt.Errorf("encode report: %w", err)
	}
	files["report.json"] = reportData
	return files, nil
}

func archiveMatchesManifest(path string, manifest ArchiveManifest) (bool, error) {
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("stat report archive: %w", err)
	}
	reader, err := zip.OpenReader(path)
	if err != nil {
		return false, nil
	}
	defer reader.Close()
	artifacts := &reportArtifacts{source: path, kind: artifactsZip, reader: reader}
	if err := artifacts.loadZipEntries(path, manifest.ReportID); err != nil {
		return false, nil
	}
	if err := artifacts.verifyManifest(); err != nil {
		return false, nil
	}
	return reflect.DeepEqual(normalizeManifest(artifacts.manifest), normalizeManifest(manifest)), nil
}

func removeLegacyReportDirectory(directory string) error {
	if err := os.RemoveAll(directory); err != nil {
		return fmt.Errorf("remove legacy report directory: %w", err)
	}
	if err := os.RemoveAll(directory + ".backup"); err != nil {
		return fmt.Errorf("remove legacy report backup: %w", err)
	}
	return nil
}

// ListedReport carries a stored report or the reason it cannot be used; the
// baseline picker shows both so unreadable runs stay visible instead of
// silently disappearing.
type ListedReport struct {
	ID     string
	Report Report
	Error  error
}

// ListReports enumerates the reports stored in the XDG runs directory as ZIP
// archives or legacy directories. Loadable reports come first, newest first,
// with the report ID breaking ties; unreadable entries follow in ID order.
func (s *Store) ListReports() []ListedReport {
	entries, err := os.ReadDir(s.runsDirectory)
	if err != nil {
		return []ListedReport{}
	}
	listed := []ListedReport{}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".lock") || strings.HasSuffix(name, ".backup") {
			continue
		}
		var id string
		switch {
		case entry.IsDir():
			id = name
		case strings.HasSuffix(name, ".zip"):
			id = strings.TrimSuffix(name, ".zip")
		default:
			continue
		}
		report, err := s.Load(id)
		listed = append(listed, ListedReport{ID: id, Report: report, Error: err})
	}
	sort.Slice(listed, func(i, j int) bool {
		left, right := listed[i], listed[j]
		if (left.Error == nil) != (right.Error == nil) {
			return left.Error == nil
		}
		if left.Error == nil {
			if !left.Report.FinishedAt.Equal(right.Report.FinishedAt) {
				return left.Report.FinishedAt.After(right.Report.FinishedAt)
			}
			return left.Report.ID < right.Report.ID
		}
		return idOfListed(left) < idOfListed(right)
	})
	return listed
}

func idOfListed(listed ListedReport) string {
	if listed.ID != "" {
		return listed.ID
	}
	return "\ufffd" + fmt.Sprint(listed.Error)
}

func (s *Store) Load(reportID string) (Report, error) {
	paths, err := s.Paths(reportID)
	if err != nil {
		return Report{}, err
	}
	if _, err := os.Stat(s.runsDirectory); err != nil {
		return Report{}, fmt.Errorf("read report: %w", err)
	}
	lock, err := s.lockReport(reportID)
	if err != nil {
		return Report{}, err
	}
	defer lock.Unlock()
	if err := recoverRunDirectory(filepath.Join(s.runsDirectory, reportID)); err != nil {
		return Report{}, err
	}
	artifacts, err := openReportArtifacts(s.runsDirectory, reportID)
	if err != nil {
		return Report{}, err
	}
	defer artifacts.close()
	data, err := artifacts.read("report.json")
	if err != nil {
		return Report{}, fmt.Errorf("read report: %w", err)
	}
	var report Report
	if err := decodeStrictJSON(data, &report); err != nil {
		return Report{}, fmt.Errorf("decode report %s: %w", paths.Archive, err)
	}
	if report.ID != reportID {
		return Report{}, fmt.Errorf("report id %q does not match requested id %q", report.ID, reportID)
	}
	if err := report.Validate(); err != nil {
		return Report{}, fmt.Errorf("validate report: %w", err)
	}
	canonical := report.Canonical()
	if err := verifyStoredArtifacts(artifacts, canonical); err != nil {
		return Report{}, err
	}
	return canonical, nil
}

func (s *Store) lockReport(reportID string) (*flock.Flock, error) {
	info, err := os.Lstat(s.runsDirectory)
	if err != nil {
		return nil, fmt.Errorf("stat UX runs directory: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, fmt.Errorf("UX runs directory is not a regular directory")
	}
	lockPath := filepath.Join(s.runsDirectory, "."+reportID+".lock")
	if info, err := os.Lstat(lockPath); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("report lock %s is a symlink", lockPath)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("stat report lock: %w", err)
	}
	lock := flock.New(lockPath)
	if err := lock.Lock(); err != nil {
		return nil, fmt.Errorf("lock UX report %s: %w", reportID, err)
	}
	return lock, nil
}

func recoverRunDirectory(directory string) error {
	backup := directory + ".backup"
	runInfo, runErr := os.Lstat(directory)
	if runErr == nil && runInfo.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("report directory %s is a symlink", directory)
	}
	if runErr != nil && !errors.Is(runErr, os.ErrNotExist) {
		return fmt.Errorf("stat report directory: %w", runErr)
	}
	backupInfo, backupErr := os.Lstat(backup)
	if backupErr == nil && backupInfo.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("report backup %s is a symlink", backup)
	}
	if backupErr != nil && !errors.Is(backupErr, os.ErrNotExist) {
		return fmt.Errorf("stat report backup: %w", backupErr)
	}
	if errors.Is(runErr, os.ErrNotExist) && backupErr == nil {
		if err := os.Rename(backup, directory); err != nil {
			return fmt.Errorf("recover report directory: %w", err)
		}
		return nil
	}
	if runErr == nil {
		if !runInfo.IsDir() {
			return fmt.Errorf("report path %s is not a directory", directory)
		}
		if backupErr == nil {
			if err := os.RemoveAll(backup); err != nil {
				return fmt.Errorf("remove stale report backup: %w", err)
			}
		}
	}
	return nil
}

func publishRunDirectory(staging, directory string) error {
	if err := rejectSymlinks(directory); err != nil {
		return err
	}
	backup := directory + ".backup"
	if _, err := os.Lstat(directory); err == nil {
		if err := os.Rename(directory, backup); err != nil {
			return fmt.Errorf("stage previous report generation: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat report generation: %w", err)
	}
	if err := os.Rename(staging, directory); err != nil {
		if _, statErr := os.Lstat(backup); statErr == nil {
			if rollbackErr := os.Rename(backup, directory); rollbackErr != nil {
				return fmt.Errorf("publish report: %v; rollback report: %w", err, rollbackErr)
			}
		}
		return fmt.Errorf("publish report generation: %w", err)
	}
	if err := os.RemoveAll(backup); err != nil {
		return fmt.Errorf("remove previous report generation: %w", err)
	}
	return nil
}

func reportDirectoriesEqual(directory, staging string) (bool, error) {
	if _, err := os.Lstat(directory); errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("stat existing report: %w", err)
	}
	if err := rejectSymlinks(directory); err != nil {
		return false, err
	}
	left, err := reportDirectoryFiles(directory)
	if err != nil {
		return false, err
	}
	right, err := reportDirectoryFiles(staging)
	if err != nil {
		return false, err
	}
	if len(left) != len(right) {
		return false, nil
	}
	for path, content := range left {
		rightContent, ok := right[path]
		if !ok || !bytes.Equal(content, rightContent) {
			return false, nil
		}
	}
	return true, nil
}

func reportDirectoryFiles(directory string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(directory, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(directory, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(relative)] = data
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read report generation: %w", err)
	}
	return files, nil
}

func rejectSymlinks(directory string) error {
	if _, err := os.Lstat(directory); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	return filepath.WalkDir(directory, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("report artifact %s is a symlink", path)
		}
		return nil
	})
}

func validateSourceEvidence(report Report) error {
	for _, evidence := range report.Evidence {
		if evidence.Path != "" && !isGeneratedEvidenceID(evidence.ID) {
			return fmt.Errorf("evidence %s references file %s that was not supplied to the store", evidence.ID, evidence.Path)
		}
	}
	return nil
}

func removeGeneratedEvidence(report *Report) {
	kept := report.Evidence[:0]
	for _, evidence := range report.Evidence {
		if !isGeneratedEvidenceID(evidence.ID) {
			kept = append(kept, evidence)
		}
	}
	report.Evidence = kept
}

func isGeneratedEvidenceID(id string) bool {
	if id == "action-log" || id == "service-events" || id == "screen-initial" || id == "screen-final" {
		return true
	}
	return strings.HasPrefix(id, "screen-step-") && (strings.HasSuffix(id, "-before") || strings.HasSuffix(id, "-after"))
}

type snapshotArtifact struct {
	id          string
	path        string
	stepNumber  int
	description string
	data        []byte
}

func snapshotArtifacts(report Report) ([]snapshotArtifact, error) {
	artifacts := []snapshotArtifact{}
	add := func(id, path string, stepNumber int, description string, snapshot *UXSnapshot) error {
		if snapshot == nil {
			return nil
		}
		data, err := json.MarshalIndent(snapshot, "", "  ")
		if err != nil {
			return fmt.Errorf("encode %s: %w", id, err)
		}
		data = append(data, '\n')
		artifacts = append(artifacts, snapshotArtifact{id: id, path: path, stepNumber: stepNumber, description: description, data: data})
		return nil
	}
	if err := add("screen-initial", "screens/initial.json", 0, "Initial screen", report.InitialSnapshot); err != nil {
		return nil, err
	}
	for _, step := range report.Steps {
		prefix := fmt.Sprintf("step-%06d", step.Number)
		if err := add("screen-"+prefix+"-before", "screens/"+prefix+"-before.json", step.Number, "Before step", step.Before); err != nil {
			return nil, err
		}
		if err := add("screen-"+prefix+"-after", "screens/"+prefix+"-after.json", step.Number, "After step", step.After); err != nil {
			return nil, err
		}
	}
	if err := add("screen-final", "screens/final.json", 0, "Final screen", report.FinalSnapshot); err != nil {
		return nil, err
	}
	return artifacts, nil
}

func addArtifactEvidence(report *Report, snapshots []snapshotArtifact, stepsData, eventsData []byte) {
	for _, artifact := range snapshots {
		upsertEvidence(report, Evidence{
			ID: artifact.id, Kind: "snapshot", Path: artifact.path, StepNumber: artifact.stepNumber,
			Description: artifact.description, SHA256: digestBytes(artifact.data),
		})
	}
	upsertEvidence(report, Evidence{ID: "action-log", Kind: "steps", Path: "steps.jsonl", SHA256: digestBytes(stepsData)})
	upsertEvidence(report, Evidence{ID: "service-events", Kind: "events", Path: "events.jsonl", SHA256: digestBytes(eventsData)})
}

func upsertEvidence(report *Report, evidence Evidence) {
	for i := range report.Evidence {
		if report.Evidence[i].ID == evidence.ID {
			report.Evidence[i] = evidence
			return
		}
	}
	report.Evidence = append(report.Evidence, evidence)
}

func verifyStoredArtifacts(artifacts *reportArtifacts, report Report) error {
	stepsData, err := encodeSteps(report.Steps)
	if err != nil {
		return fmt.Errorf("encode expected steps: %w", err)
	}
	if err := verifyReportArtifact(artifacts, "steps.jsonl", stepsData); err != nil {
		return err
	}
	eventsData, err := encodeEvents(report.Events)
	if err != nil {
		return fmt.Errorf("encode expected events: %w", err)
	}
	if err := verifyReportArtifact(artifacts, "events.jsonl", eventsData); err != nil {
		return err
	}
	if err := verifyReportArtifact(artifacts, "report.md", renderReportMarkdown(report)); err != nil {
		if legacyErr := verifyReportArtifact(artifacts, "report.md", withoutFingerprintMarkers(renderReportMarkdown(report))); legacyErr != nil {
			return err
		}
	}
	snapshots, err := snapshotArtifacts(report)
	if err != nil {
		return err
	}
	for _, artifact := range snapshots {
		if err := verifyReportArtifact(artifacts, artifact.path, artifact.data); err != nil {
			return err
		}
	}
	for _, evidence := range report.Evidence {
		if evidence.Path == "" || evidence.SHA256 == "" {
			continue
		}
		data, err := artifacts.read(evidence.Path)
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("evidence %s file %s is missing", evidence.ID, evidence.Path)
		}
		if err != nil {
			return fmt.Errorf("read evidence %s: %w", evidence.ID, err)
		}
		if digestBytes(data) != evidence.SHA256 {
			return fmt.Errorf("evidence %s checksum mismatch", evidence.ID)
		}
	}
	return nil
}

func verifyReportArtifact(artifacts *reportArtifacts, relativePath string, expected []byte) error {
	actual, err := artifacts.read(relativePath)
	if err != nil {
		return fmt.Errorf("read report artifact %s: %w", relativePath, err)
	}
	if !bytes.Equal(actual, expected) {
		index := 0
		for index < len(actual) && index < len(expected) && actual[index] == expected[index] {
			index++
		}
		actualEnd := min(index+80, len(actual))
		expectedEnd := min(index+80, len(expected))
		return fmt.Errorf("report artifact %s is corrupt or inconsistent with report.json at byte %d: got %q, want %q", relativePath, index, actual[index:actualEnd], expected[index:expectedEnd])
	}
	return nil
}

func marshalReportJSON(report Report) ([]byte, error) {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func encodeSteps(steps []Step) ([]byte, error) {
	var buffer bytes.Buffer
	for _, step := range steps {
		data, err := json.Marshal(step)
		if err != nil {
			return nil, err
		}
		buffer.Write(data)
		buffer.WriteByte('\n')
	}
	return buffer.Bytes(), nil
}

func encodeEvents(events []ServiceEvent) ([]byte, error) {
	var buffer bytes.Buffer
	for _, event := range events {
		data, err := json.Marshal(event)
		if err != nil {
			return nil, err
		}
		buffer.Write(data)
		buffer.WriteByte('\n')
	}
	return buffer.Bytes(), nil
}

func decodeStrictJSON(data []byte, target any) error {
	if err := rejectDuplicateJSONKeys(data); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("multiple JSON values are not supported")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func rejectDuplicateJSONKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := scanJSONValue(decoder); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("multiple JSON values are not supported")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func scanJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := map[string]struct{}{}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return fmt.Errorf("JSON object key is not a string")
			}
			if _, ok := seen[key]; ok {
				return fmt.Errorf("duplicate JSON object key %q", key)
			}
			seen[key] = struct{}{}
			if err := scanJSONValue(decoder); err != nil {
				return err
			}
		}
		_, err = decoder.Token()
		return err
	case '[':
		for decoder.More() {
			if err := scanJSONValue(decoder); err != nil {
				return err
			}
		}
		_, err = decoder.Token()
		return err
	default:
		return fmt.Errorf("unexpected JSON delimiter %q", delimiter)
	}
}

func digestBytes(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func withoutFingerprintMarkers(data []byte) []byte {
	lines := strings.Split(string(data), "\n")
	kept := lines[:0]
	for _, line := range lines {
		if strings.HasPrefix(line, "<!-- tasking-ux:fingerprint=") {
			continue
		}
		kept = append(kept, line)
	}
	return []byte(strings.Join(kept, "\n"))
}

func renderReportMarkdown(report Report) []byte {
	var builder strings.Builder
	renderReportMarkdownHeader(&builder, report)
	renderReportMarkdownCriteria(&builder, report)
	renderReportMarkdownSteps(&builder, report)
	renderReportMarkdownFindings(&builder, report)
	renderReportMarkdownEvents(&builder, report)
	renderReportMarkdownEvidence(&builder, report)
	return []byte(builder.String())
}

func renderReportMarkdownHeader(builder *strings.Builder, report Report) {
	fmt.Fprintf(builder, "# UX report %s\n\n", report.ID)
	fmt.Fprintf(builder, "- Scenario: `%s` (version %d)\n", report.ScenarioID, report.ScenarioVersion)
	fmt.Fprintf(builder, "- Persona: `%s`\n", report.PersonaID)
	fmt.Fprintf(builder, "- Fixture version: %d\n", report.FixtureVersion)
	fmt.Fprintf(builder, "- Rules version: %d\n", report.RulesVersion)
	if report.Locale != "" {
		fmt.Fprintf(builder, "- Locale: %s\n", report.Locale)
	}
	fmt.Fprintf(builder, "- Started: %s\n", report.StartedAt.UTC().Format(time.RFC3339Nano))
	fmt.Fprintf(builder, "- Finished: %s\n", report.FinishedAt.UTC().Format(time.RFC3339Nano))
	fmt.Fprintf(builder, "- Goal achieved: %t\n", report.GoalAchieved)
	fmt.Fprintf(builder, "- End reason: %s\n", report.EndReason)
	if report.ReplayOfReportID != "" {
		fmt.Fprintf(builder, "- Replay of: `%s`\n", report.ReplayOfReportID)
	}
	fmt.Fprintf(builder, "\n## Summary\n\n%s\n", report.Summary)
}

func renderReportMarkdownCriteria(builder *strings.Builder, report Report) {
	builder.WriteString("\n## Success criteria\n\n")
	for _, criterion := range report.Criteria {
		fmt.Fprintf(builder, "- `%s`: achieved=%t", criterion.CriterionID, criterion.Achieved)
		if criterion.Actual != "" {
			fmt.Fprintf(builder, "; actual: %s", criterion.Actual)
		}
		if len(criterion.EvidenceIDs) > 0 {
			fmt.Fprintf(builder, "; evidence: `%s`", strings.Join(criterion.EvidenceIDs, "`, `"))
		}
		builder.WriteByte('\n')
	}
}

func renderReportMarkdownSteps(builder *strings.Builder, report Report) {
	builder.WriteString("\n## Steps\n\n")
	for _, step := range report.Steps {
		fmt.Fprintf(builder, "### Step %d\n\n", step.Number)
		fmt.Fprintf(builder, "- Expectation: %s\n", step.Expectation)
		fmt.Fprintf(builder, "- Action: %s\n", formatAction(step.Action))
		fmt.Fprintf(builder, "- Timestamp: %s\n", step.Timestamp.UTC().Format(time.RFC3339Nano))
		if len(step.EvidenceIDs) > 0 {
			fmt.Fprintf(builder, "- Evidence: `%s`\n", strings.Join(step.EvidenceIDs, "`, `"))
		}
		for _, change := range step.StateChanges {
			fmt.Fprintf(builder, "- State `%s`: %q → %q\n", change.Path, change.Before, change.After)
		}
		if step.LimitReached {
			builder.WriteString("- Step limit reached\n")
		}
		builder.WriteByte('\n')
	}
}

func renderReportMarkdownFindings(builder *strings.Builder, report Report) {
	builder.WriteString("## Findings\n\n")
	for _, finding := range report.Findings {
		fmt.Fprintf(builder, "### %s\n\n", finding.ID)
		fmt.Fprintf(builder, "- Origin: %s\n", finding.Origin)
		if finding.RuleID != "" {
			fmt.Fprintf(builder, "- Rule: `%s` (version %d)\n", finding.RuleID, finding.RulesVersion)
		}
		fmt.Fprintf(builder, "- Category: %s\n- Severity: %s\n", finding.Category, finding.Severity)
		fmt.Fprintf(builder, "- Screen: `%s`\n", finding.Screen)
		if finding.ControlID != "" {
			fmt.Fprintf(builder, "- Control: `%s`\n", finding.ControlID)
		}
		fmt.Fprintf(builder, "- Expected: %s\n- Actual: %s\n- Impact: %s\n", finding.Expected, finding.Actual, finding.Impact)
		if finding.Suggestion != "" {
			fmt.Fprintf(builder, "- Suggestion: %s\n", finding.Suggestion)
		}
		if finding.Fingerprint != "" {
			fmt.Fprintf(builder, "- Fingerprint: `%s`\n", finding.Fingerprint)
			fmt.Fprintf(builder, "<!-- tasking-ux:fingerprint=%s -->\n", finding.Fingerprint)
		}
		fmt.Fprintf(builder, "- Evidence: `%s`\n\n", strings.Join(finding.EvidenceIDs, "`, `"))
	}
}

func renderReportMarkdownEvents(builder *strings.Builder, report Report) {
	builder.WriteString("## Service events\n\n")
	for _, event := range report.Events {
		fmt.Fprintf(builder, "- %d %s `%s` success=%t", event.Sequence, event.Timestamp.UTC().Format(time.RFC3339Nano), event.Operation, event.Success)
		if event.EntityID != "" {
			fmt.Fprintf(builder, " entity=`%s`", event.EntityID)
		}
		if event.Message != "" {
			fmt.Fprintf(builder, " message=%s", event.Message)
		}
		if event.Error != "" {
			fmt.Fprintf(builder, " error=%s", event.Error)
		}
		builder.WriteByte('\n')
	}
}

func renderReportMarkdownEvidence(builder *strings.Builder, report Report) {
	builder.WriteString("\n## Evidence\n\n")
	for _, evidence := range report.Evidence {
		fmt.Fprintf(builder, "- `%s` (%s)", evidence.ID, evidence.Kind)
		if evidence.Path != "" {
			fmt.Fprintf(builder, ": `%s`", evidence.Path)
		}
		if evidence.StepNumber > 0 {
			fmt.Fprintf(builder, ", step %d", evidence.StepNumber)
		}
		if evidence.Description != "" {
			fmt.Fprintf(builder, " — %s", evidence.Description)
		}
		builder.WriteByte('\n')
	}
}

func formatAction(action Action) string {
	switch {
	case action.Key != nil:
		if len(action.Key.Modifiers) > 0 {
			return fmt.Sprintf("key `%s+%s`", strings.Join(action.Key.Modifiers, "+"), action.Key.Key)
		}
		return fmt.Sprintf("key `%s`", action.Key.Key)
	case action.Text != nil:
		return fmt.Sprintf("text %q", action.Text.Text)
	case action.Click != nil:
		if action.Click.ControlID != "" {
			return fmt.Sprintf("click `%s`", action.Click.ControlID)
		}
		return fmt.Sprintf("click (%d,%d)", action.Click.X, action.Click.Y)
	case action.Resize != nil:
		return fmt.Sprintf("resize %dx%d", action.Resize.Width, action.Resize.Height)
	default:
		return "invalid action"
	}
}
