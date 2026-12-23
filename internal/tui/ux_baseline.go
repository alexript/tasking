package tui

import (
	"sort"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// ActionUXBaseline identifies the read-only baseline viewer opened from the
// UX resources browser; baselines are generated artifacts and cannot be edited.
const ActionUXBaseline ActionID = "ux.baseline"

type UXBaselineScreen struct {
	app      *App
	Layout   *tview.Flex
	View     *tview.TextView
	Footer   *tview.TextView
	name     string
	baseline ux.Baseline
	related  []string
}

// ShowUXBaseline opens the read-only baseline viewer for the stable baseline
// name; the browser screen stays underneath so closing returns to it.
func (a *App) ShowUXBaseline(name string) (*UXBaselineScreen, error) {
	baseline, err := a.Service.LoadUXBaseline(name)
	if err != nil {
		return nil, err
	}
	screen := &UXBaselineScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow), View: tview.NewTextView(), Footer: tview.NewTextView(),
		name: name, baseline: baseline,
	}
	screen.View.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXBaseline), l10n.Tr("tui.ux_group_baseline")+" "+name))
	screen.View.SetWrap(true).SetScrollable(true).SetDynamicColors(true)
	screen.Footer.SetText(l10n.Tr("tui.ux_baseline_footer"))
	screen.Layout.AddItem(screen.View, 0, 1, true).AddItem(screen.Footer, 1, 0, false)
	screen.Layout.SetInputCapture(screen.handleInput)
	screen.related = a.relatedBaselines(baseline)
	screen.render()
	a.activeUXBaseline = screen
	a.Pages.AddAndSwitchToPage("ux-baseline", screen.Layout, true)
	a.Application.SetFocus(screen.View)
	return screen, nil
}

func (s *UXBaselineScreen) handleInput(event *tcell.EventKey) *tcell.EventKey {
	if event.Key() == tcell.KeyEscape {
		s.Close()
		return nil
	}
	if event.Key() != tcell.KeyRune {
		return event
	}
	switch event.Rune() {
	case 'p':
		s.openResource(ux.ResourcePersona, s.baseline.Report.PersonaID)
	case 's':
		s.openResource(ux.ResourceScenario, s.baseline.Report.ScenarioID)
	case 'b':
		s.openNextBaseline()
	case 'u':
		s.app.ShowUXBaselineUpdate(s.name)
	case 'r':
		s.app.replayUXReport(s.baseline.SourceReportID)
	case 'c':
		s.app.ShowUXCompare(s.baseline)
	}
	return event
}

func (s *UXBaselineScreen) openResource(kind ux.ResourceKind, id string) {
	if id == "" {
		return
	}
	path, ok := s.resourcePath(kind, id)
	if !ok {
		return
	}
	s.Close()
	var err error
	if kind == ux.ResourcePersona {
		_, err = s.app.ShowPersonaForm(path)
	} else {
		_, err = s.app.ShowScenarioForm(path)
	}
	if err != nil {
		s.app.setError(err)
	}
}

func (s *UXBaselineScreen) resourcePath(kind ux.ResourceKind, id string) (string, bool) {
	for _, summary := range s.app.Service.ListUXResources(true) {
		if summary.Kind == kind && summary.ID == id {
			return summary.Path, true
		}
	}
	return "", false
}

func (s *UXBaselineScreen) openNextBaseline() {
	if len(s.related) == 0 {
		return
	}
	next := s.related[0]
	for index, name := range s.related {
		if name == s.name && index+1 < len(s.related) {
			next = s.related[index+1]
			break
		}
	}
	if _, err := s.app.ShowUXBaseline(next); err != nil {
		s.app.setError(err)
	}
}

func (s *UXBaselineScreen) render() {
	jsonHash := uxResourceHash(s.app.Service, s.name, ".json")
	markdownHash := uxResourceHash(s.app.Service, s.name, ".md")
	s.View.SetText(baselineDetailText(s.baseline, jsonHash, markdownHash, s.related))
}

// Refresh reloads the baseline after an update so the read-only view follows
// the stored content.
func (s *UXBaselineScreen) Refresh() {
	baseline, err := s.app.Service.LoadUXBaseline(s.name)
	if err != nil {
		s.app.setError(err)
		return
	}
	s.baseline = baseline
	s.related = s.app.relatedBaselines(baseline)
	s.render()
}

// uxResourceHash returns the short storage digest of a managed resource file
// or "-" when the file is missing; digests come from the storage version and
// never from absolute paths.
func uxResourceHash(service *service.Service, name, extension string) string {
	path, err := ux.BaselineResourcePath(name, extension)
	if err != nil {
		return "-"
	}
	snapshot, err := service.ReadUXResource(path)
	if err != nil || snapshot.Version.Digest == "" {
		return "-"
	}
	return shortHash(snapshot.Version.Digest)
}

func (s *UXBaselineScreen) Close() {
	s.app.activeUXBaseline = nil
	s.app.Pages.RemovePage("ux-baseline")
	if browser := s.app.activeUXResources; browser != nil {
		s.app.Pages.SwitchToPage("ux-resources")
		s.app.Application.SetFocus(browser.List)
		return
	}
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}

// relatedBaselines lists the saved baselines that share the scenario of the
// given baseline, sorted by stable name; they are the reports the viewer can
// navigate to.
func (a *App) relatedBaselines(baseline ux.Baseline) []string {
	var names []string
	for _, summary := range dedupeBaselineArtifacts(a.Service.ListUXResources(true)) {
		if summary.Kind != ux.ResourceBaseline {
			continue
		}
		name := uxResourceIDOrName(summary)
		if name == "" || name == baseline.Name {
			continue
		}
		other, err := a.Service.LoadUXBaseline(name)
		if err != nil || other.Report.ScenarioID != baseline.Report.ScenarioID {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// dedupeBaselineArtifacts hides the Markdown twin of a baseline while the
// JSON file exists, so one stable baseline name is one browser entry.
func dedupeBaselineArtifacts(summaries []service.UXResourceSummary) []service.UXResourceSummary {
	jsonPaths := map[string]bool{}
	for _, summary := range summaries {
		if summary.Kind == ux.ResourceBaseline && strings.HasSuffix(summary.Path, ".json") {
			jsonPaths[strings.TrimSuffix(summary.Path, ".json")] = true
		}
	}
	if len(jsonPaths) == 0 {
		return summaries
	}
	deduped := make([]service.UXResourceSummary, 0, len(summaries))
	for _, summary := range summaries {
		if summary.Kind == ux.ResourceBaseline && strings.HasSuffix(summary.Path, ".md") && jsonPaths[strings.TrimSuffix(summary.Path, ".md")] {
			continue
		}
		deduped = append(deduped, summary)
	}
	return deduped
}

// baselinePreview renders the browser preview for a baseline resource; it
// returns an empty string when the baseline cannot be loaded so the caller
// falls back to the generic resource preview.
func (s *UXResourcesScreen) baselinePreview(summary service.UXResourceSummary) string {
	baseline, err := s.app.Service.LoadUXBaseline(uxResourceIDOrName(summary))
	if err != nil {
		return ""
	}
	report := baseline.Report
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.ux_id", baseline.Name) + "\n")
	b.WriteString(l10n.Tr("tui.ux_path", summary.Path) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_source", baseline.SourceReportID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_persona", report.PersonaID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_scenario", report.ScenarioID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_versions", report.ScenarioVersion, report.FixtureVersion, report.RulesVersion) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_date", report.FinishedAt.UTC().Format("2006-01-02 15:04")) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_goal", yesNo(report.GoalAchieved)) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_snapshots", yesNo(ux.ReportHasSnapshots(report))) + "\n")
	if summary.Archived {
		b.WriteString(l10n.Tr("tui.ux_archived"))
	}
	b.WriteString("\n")
	b.WriteString(l10n.Tr("tui.ux_relations", strings.Join(s.relations(summary), ", ")) + "\n")
	return b.String()
}

// uxReportPreviewText renders the creation preview of a stored report: the
// same header the baseline viewer shows plus the read-only criteria, findings
// and evidence content before anything is saved.
func uxReportPreviewText(report ux.Report) string {
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.ux_id", report.ID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_date", report.FinishedAt.UTC().Format("2006-01-02 15:04")) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_persona", report.PersonaID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_scenario", report.ScenarioID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_versions", report.ScenarioVersion, report.FixtureVersion, report.RulesVersion) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_goal", yesNo(report.GoalAchieved)) + "\n")
	b.WriteString(l10n.Tr("tui.ux_report_end_reason", report.EndReason) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_snapshots", yesNo(ux.ReportHasSnapshots(report))) + "\n")
	metrics := ux.ReportMetrics(report)
	b.WriteString(l10n.Tr("tui.ux_baseline_metrics", metrics.Steps, metrics.Returns, metrics.Deadlocks, metrics.RuleFindings) + "\n")
	b.WriteString("\n")
	if strings.TrimSpace(report.Summary) != "" {
		b.WriteString(l10n.Tr("tui.ux_baseline_summary") + "\n")
		b.WriteString(strings.TrimSpace(report.Summary) + "\n\n")
	}
	b.WriteString(l10n.Tr("tui.ux_baseline_criteria", len(report.Criteria)) + "\n")
	for _, criterion := range report.Criteria {
		b.WriteString(criterionLine(criterion) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_findings", len(report.Findings)) + "\n")
	for _, line := range findingLines(report.Findings) {
		b.WriteString(line + "\n")
	}
	b.WriteString("\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_evidence", len(report.Evidence)) + "\n")
	for _, evidence := range report.Evidence {
		b.WriteString(evidenceLine(evidence) + "\n")
	}
	return b.String()
}

func baselineDetailText(baseline ux.Baseline, jsonHash, markdownHash string, related []string) string {
	report := baseline.Report
	var b strings.Builder
	b.WriteString(l10n.Tr("tui.ux_id", baseline.Name) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_source", baseline.SourceReportID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_persona", report.PersonaID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_scenario", report.ScenarioID) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_versions", report.ScenarioVersion, report.FixtureVersion, report.RulesVersion) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_date", report.FinishedAt.UTC().Format("2006-01-02 15:04")) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_goal", yesNo(report.GoalAchieved)) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_snapshots", yesNo(ux.ReportHasSnapshots(report))) + "\n")
	metrics := ux.ReportMetrics(report)
	b.WriteString(l10n.Tr("tui.ux_baseline_metrics", metrics.Steps, metrics.Returns, metrics.Deadlocks, metrics.RuleFindings) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_hashes", jsonHash, markdownHash) + "\n")
	if report.ReplayOfReportID != "" {
		b.WriteString(l10n.Tr("tui.ux_baseline_replay_of", report.ReplayOfReportID) + "\n")
	}
	b.WriteString("\n")
	if strings.TrimSpace(report.Summary) != "" {
		b.WriteString(l10n.Tr("tui.ux_baseline_summary") + "\n")
		b.WriteString(strings.TrimSpace(report.Summary) + "\n\n")
	}
	b.WriteString(l10n.Tr("tui.ux_baseline_criteria", len(report.Criteria)) + "\n")
	for _, criterion := range report.Criteria {
		b.WriteString(criterionLine(criterion) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_findings", len(report.Findings)) + "\n")
	for _, line := range findingLines(report.Findings) {
		b.WriteString(line + "\n")
	}
	b.WriteString("\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_evidence", len(report.Evidence)) + "\n")
	for _, evidence := range report.Evidence {
		b.WriteString(evidenceLine(evidence) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_related", strings.Join(reportChain(baseline), ", ")) + "\n")
	b.WriteString(l10n.Tr("tui.ux_baseline_related_baselines", joinOrNone(related)) + "\n")
	return b.String()
}

func criterionLine(criterion ux.CriterionResult) string {
	mark := "✗"
	if criterion.Achieved {
		mark = "✓"
	}
	var b strings.Builder
	b.WriteString(mark + " " + criterion.CriterionID)
	if criterion.Actual != "" {
		b.WriteString(l10n.Tr("tui.ux_baseline_actual", criterion.Actual))
	}
	if len(criterion.EvidenceIDs) > 0 {
		b.WriteString(l10n.Tr("tui.ux_baseline_evidence_ids", strings.Join(criterion.EvidenceIDs, ", ")))
	}
	return b.String()
}

var findingSeverityRank = map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3, "info": 4}

func severityRank(severity string) (int, string) {
	lower := strings.ToLower(severity)
	if rank, ok := findingSeverityRank[lower]; ok {
		return rank, lower
	}
	return len(findingSeverityRank), lower
}

func findingLines(findings []ux.Finding) []string {
	sorted := append([]ux.Finding(nil), findings...)
	sort.Slice(sorted, func(i, j int) bool {
		leftRank, leftSeverity := severityRank(sorted[i].Severity)
		rightRank, rightSeverity := severityRank(sorted[j].Severity)
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		if leftSeverity != rightSeverity {
			return leftSeverity < rightSeverity
		}
		left := fingerprintOf(sorted[i])
		right := fingerprintOf(sorted[j])
		if left != right {
			return left < right
		}
		return sorted[i].ID < sorted[j].ID
	})
	lines := make([]string, 0, len(sorted))
	for _, finding := range sorted {
		lines = append(lines, findingLinesFor(finding)...)
	}
	return lines
}

func fingerprintOf(finding ux.Finding) string {
	if finding.Fingerprint != "" {
		return finding.Fingerprint
	}
	return ux.FingerprintFinding(finding)
}

func findingLinesFor(finding ux.Finding) []string {
	var b strings.Builder
	b.WriteString("● " + finding.Severity + " · " + finding.ID)
	if finding.Origin == ux.FindingOriginRule {
		b.WriteString(l10n.Tr("tui.ux_baseline_finding_rule", finding.RuleID, finding.RulesVersion))
	}
	b.WriteString(" · " + finding.Category)
	lines := []string{b.String()}
	details := []string{}
	if finding.Screen != "" {
		detail := l10n.Tr("tui.ux_baseline_screen", finding.Screen)
		if finding.ControlID != "" {
			detail += l10n.Tr("tui.ux_baseline_control", finding.ControlID)
		}
		details = append(details, detail)
	}
	details = append(details,
		l10n.Tr("tui.ux_baseline_expected", finding.Expected),
		l10n.Tr("tui.ux_baseline_actual", finding.Actual),
		l10n.Tr("tui.ux_baseline_impact", finding.Impact),
	)
	if finding.Suggestion != "" {
		details = append(details, l10n.Tr("tui.ux_baseline_suggestion", finding.Suggestion))
	}
	details = append(details, l10n.Tr("tui.ux_baseline_fingerprint", fingerprintOf(finding)))
	if len(finding.EvidenceIDs) > 0 {
		details = append(details, l10n.Tr("tui.ux_baseline_evidence_ids", strings.Join(finding.EvidenceIDs, ", ")))
	}
	for _, detail := range details {
		normalized := strings.TrimSpace(detail)
		normalized = strings.TrimPrefix(normalized, "·")
		lines = append(lines, "  · "+strings.TrimSpace(normalized))
	}
	return lines
}

func evidenceLine(evidence ux.Evidence) string {
	var b strings.Builder
	b.WriteString("- " + evidence.ID + " · " + evidence.Kind)
	if evidence.StepNumber > 0 {
		b.WriteString(l10n.Tr("tui.ux_baseline_evidence_step", evidence.StepNumber))
	}
	if evidence.Path != "" {
		b.WriteString(l10n.Tr("tui.ux_baseline_evidence_path", evidence.Path))
	}
	if evidence.SHA256 != "" {
		b.WriteString(l10n.Tr("tui.ux_baseline_evidence_sha256", shortHash(evidence.SHA256)))
	}
	return b.String()
}

// reportChain lists the source report and the replay reference stored in the
// baseline; the baseline serializes only identifiers, never absolute paths.
func reportChain(baseline ux.Baseline) []string {
	chain := []string{l10n.Tr("tui.ux_report_source", baseline.SourceReportID)}
	if replay := baseline.Report.ReplayOfReportID; replay != "" {
		chain = append(chain, l10n.Tr("tui.ux_report_replay", replay))
	}
	return chain
}

func yesNo(value bool) string {
	if value {
		return l10n.Tr("tui.yes")
	}
	return l10n.Tr("tui.no")
}

func joinOrNone(values []string) string {
	if len(values) == 0 {
		return l10n.Tr("tui.ux_no_relations")
	}
	return strings.Join(values, ", ")
}

func shortHash(hash string) string {
	if len(hash) > 12 {
		return hash[:12]
	}
	return hash
}
