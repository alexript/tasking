package tui

import (
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// uxRelationEntry is one openable reference of the relations screen. Overlay
// entries keep the list underneath: closing the opened view returns to it.
type uxRelationEntry struct {
	primary   string
	secondary string
	overlay   bool
	open      func()
}

// UXRelationsScreen lists the references of the selected UX resource and
// opens the related baseline, persona, scenario or report on Enter.
type UXRelationsScreen struct {
	app     *App
	Layout  *tview.Flex
	List    *tview.List
	Preview *tview.TextView
	Footer  *tview.TextView

	summary service.UXResourceSummary
	entries []uxRelationEntry
}

// ShowUXRelations opens the relation list of the given resource; the browser
// stays underneath so closing returns to it.
func (a *App) ShowUXRelations(summary service.UXResourceSummary) *UXRelationsScreen {
	a.Pages.RemovePage("ux-relations")
	screen := &UXRelationsScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		List: tview.NewList(), Preview: tview.NewTextView(), Footer: tview.NewTextView(),
		summary: summary,
	}
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXResources), l10n.Tr("tui.ux_relations", uxResourceIDOrName(summary))))
	screen.List.SetChangedFunc(func(index int, _, _ string, _ rune) { screen.previewAt(index) })
	screen.List.SetSelectedFunc(func(index int, _, _ string, _ rune) { screen.openAt(index) })
	screen.Preview.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXResources), l10n.Tr("tui.preview")))
	screen.Preview.SetWrap(true)
	screen.Footer.SetText(l10n.Tr("tui.ux_relations_footer"))
	screen.Layout.AddItem(tview.NewFlex().
		AddItem(screen.List, 0, 1, true).AddItem(screen.Preview, 0, 1, false), 0, 1, true).
		AddItem(screen.Footer, 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		return event
	})
	screen.refresh()
	a.activeUXRelations = screen
	a.Pages.AddAndSwitchToPage("ux-relations", screen.Layout, true)
	a.Application.SetFocus(screen.List)
	return screen
}

// Close returns to the UX browser keeping the selected resource.
func (s *UXRelationsScreen) Close() {
	if s.app.activeUXRelations != s {
		return
	}
	s.app.activeUXRelations = nil
	s.app.Pages.RemovePage("ux-relations")
	s.app.Pages.SwitchToPage("ux-resources")
	s.app.Application.SetFocus(s.app.activeUXResources.List)
}

func (s *UXRelationsScreen) refresh() {
	s.entries = s.buildEntries()
	s.List.Clear()
	for _, entry := range s.entries {
		s.List.AddItem(tview.Escape(entry.primary), tview.Escape(entry.secondary), 0, nil)
	}
	if len(s.entries) == 0 {
		s.Preview.SetText(l10n.Tr("tui.ux_no_relations"))
		return
	}
	s.List.SetCurrentItem(0)
	s.previewAt(0)
}

// entryAt returns the relation entry at the given list index. Selection
// callbacks fire before tview moves the current item, so they must pass the
// index explicitly instead of reading GetCurrentItem.
func (s *UXRelationsScreen) entryAt(index int) (uxRelationEntry, bool) {
	if index < 0 || index >= len(s.entries) {
		return uxRelationEntry{}, false
	}
	return s.entries[index], true
}

func (s *UXRelationsScreen) preview() {
	s.previewAt(s.List.GetCurrentItem())
}

func (s *UXRelationsScreen) previewAt(index int) {
	entry, ok := s.entryAt(index)
	if !ok {
		s.Preview.SetText(l10n.Tr("tui.ux_no_relations"))
		return
	}
	var text strings.Builder
	text.WriteString(entry.primary + "\n")
	if entry.secondary != "" {
		text.WriteString(entry.secondary + "\n")
	}
	s.Preview.SetText(text.String())
}

func (s *UXRelationsScreen) openSelected() {
	s.openAt(s.List.GetCurrentItem())
}

func (s *UXRelationsScreen) openAt(index int) {
	entry, ok := s.entryAt(index)
	if !ok {
		return
	}
	if !entry.overlay {
		s.Close()
	}
	entry.open()
}

// buildEntries turns the reference index of the resource into openable
// entries: for personas and scenarios the baselines and reports using them,
// for baselines the pinned persona, scenario, source report and the replays
// of that report. Archived resources stay openable through their archive path.
func (s *UXRelationsScreen) buildEntries() []uxRelationEntry {
	refs, _ := s.app.Service.UXReferences()
	var entries []uxRelationEntry
	switch s.summary.Kind {
	case ux.ResourcePersona, ux.ResourceScenario:
		id := uxResourceIDOrName(s.summary)
		for _, usage := range refs.Usages(s.summary.Kind, id) {
			secondary := uxRelationVersions(usage.ScenarioID, usage.ScenarioVersion, usage.FixtureVersion, usage.RulesVersion)
			if usage.ReplayOf != "" {
				secondary += " · " + l10n.Tr("tui.ux_rel_replay_of", usage.ReplayOf)
			}
			if usage.Source == ux.ReferenceBaseline {
				name := usage.Name
				entries = append(entries, uxRelationEntry{
					primary:   uxRelationGroup(ux.ResourceBaseline, name),
					secondary: secondary,
					open: func() {
						if _, err := s.app.ShowUXBaseline(name); err != nil {
							s.app.setError(err)
						}
					},
				})
				continue
			}
			reportID := usage.ReportID
			entries = append(entries, uxRelationEntry{
				primary:   uxRelationReport(reportID),
				secondary: secondary,
				overlay:   true,
				open: func() {
					if _, err := s.app.ShowUXReport(reportID); err != nil {
						s.app.setError(err)
					}
				},
			})
		}
	case ux.ResourceBaseline:
		info, ok := refs.Baseline(uxResourceIDOrName(s.summary))
		if !ok {
			return entries
		}
		if entry, ok := s.resourceEntry(ux.ResourcePersona, info.PersonaID, uxRelationVersions(info.ScenarioID, info.ScenarioVersion, info.FixtureVersion, info.RulesVersion)); ok {
			entries = append(entries, entry)
		}
		if entry, ok := s.resourceEntry(ux.ResourceScenario, info.ScenarioID, uxRelationVersions(info.ScenarioID, info.ScenarioVersion, info.FixtureVersion, info.RulesVersion)); ok {
			entries = append(entries, entry)
		}
		if info.ReportID != "" {
			reportID := info.ReportID
			entries = append(entries, uxRelationEntry{
				primary:   uxRelationReport(reportID),
				secondary: uxRelationVersions(info.ScenarioID, info.ScenarioVersion, info.FixtureVersion, info.RulesVersion),
				overlay:   true,
				open: func() {
					if _, err := s.app.ShowUXReport(reportID); err != nil {
						s.app.setError(err)
					}
				},
			})
			for _, replayID := range refs.ReplaysOfReport(reportID) {
				replay := replayID
				entries = append(entries, uxRelationEntry{
					primary:   uxRelationReport(replay),
					secondary: uxRelationVersions(info.ScenarioID, info.ScenarioVersion, info.FixtureVersion, info.RulesVersion) + " · " + l10n.Tr("tui.ux_rel_replay_of", reportID),
					overlay:   true,
					open: func() {
						if _, err := s.app.ShowUXReport(replay); err != nil {
							s.app.setError(err)
						}
					},
				})
			}
		}
	}
	return entries
}

// resourceEntry builds the entry for a persona or scenario pinned by the
// baseline, marking the entry when the resource cannot be found anywhere.
// The versions describe the report context the baseline pins.
func (s *UXRelationsScreen) resourceEntry(kind ux.ResourceKind, id, versions string) (uxRelationEntry, bool) {
	if id == "" {
		return uxRelationEntry{}, false
	}
	primary := uxRelationGroup(kind, id)
	summary, found := uxResourceSummaryByID(s.app, kind, id)
	if found {
		if summary.Archived {
			primary += l10n.Tr("tui.ux_archived")
		}
		path := summary.Path
		return uxRelationEntry{
			primary:   primary,
			secondary: versions + " · " + l10n.Tr("tui.ux_path", path),
			open:      func() { s.openResource(kind, path) },
		}, true
	}
	primary += " (" + l10n.Tr("tui.ux_rel_missing") + ")"
	return uxRelationEntry{
		primary: primary,
		open: func() {
			s.app.setError(&missingUXResourceError{kind: kind, id: id})
		},
	}, true
}

func (s *UXRelationsScreen) openResource(kind ux.ResourceKind, path string) {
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

type missingUXResourceError struct {
	kind ux.ResourceKind
	id   string
}

func (e *missingUXResourceError) Error() string {
	return l10n.Tr("tui.ux_rel_missing_resource", e.kind, e.id)
}

func uxResourceSummaryByID(app *App, kind ux.ResourceKind, id string) (service.UXResourceSummary, bool) {
	for _, summary := range app.Service.ListUXResources(true) {
		if summary.Kind == kind && summary.ID == id {
			return summary, true
		}
	}
	return service.UXResourceSummary{}, false
}

// UXReportScreen is the read-only viewer for a report stored in the XDG runs
// directory.
type UXReportScreen struct {
	app    *App
	Layout *tview.Flex
	View   *tview.TextView
	page   string
}

// ShowUXReport opens the read-only viewer of the stored report; the relations
// screen stays underneath so closing returns to it.
func (a *App) ShowUXReport(reportID string) (*UXReportScreen, error) {
	var report *ux.Report
	for _, listed := range a.Service.ListUXReports() {
		if listed.Error == nil && listed.ID == reportID {
			current := listed.Report
			report = &current
			break
		}
	}
	if report == nil {
		return nil, &uxReportMissingError{id: reportID}
	}
	a.Pages.RemovePage("ux-report-" + reportID)
	screen := &UXReportScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		View: tview.NewTextView(), page: "ux-report-" + reportID,
	}
	screen.View.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXResources), uxRelationReport(reportID)))
	screen.View.SetWrap(true).SetScrollable(true).SetDynamicColors(true)
	footer := tview.NewTextView()
	footer.SetText(l10n.Tr("tui.ux_report_footer"))
	screen.Layout.AddItem(screen.View, 0, 1, true).AddItem(footer, 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		return event
	})
	screen.View.SetText(uxReportPreviewText(*report))
	a.activeUXReport = screen
	a.Pages.AddAndSwitchToPage(screen.page, screen.Layout, true)
	a.Application.SetFocus(screen.View)
	return screen, nil
}

// Close returns to the relations screen when it is open, else to the UX
// browser, else to the main tree.
func (s *UXReportScreen) Close() {
	if s.app.activeUXReport != s {
		return
	}
	s.app.activeUXReport = nil
	s.app.Pages.RemovePage(s.page)
	switch {
	case s.app.activeUXRelations != nil:
		s.app.Pages.SwitchToPage("ux-relations")
		s.app.Application.SetFocus(s.app.activeUXRelations.List)
	case s.app.activeUXResources != nil:
		s.app.Pages.SwitchToPage("ux-resources")
		s.app.Application.SetFocus(s.app.activeUXResources.List)
	default:
		s.app.Pages.SwitchToPage("main")
		s.app.Application.SetFocus(s.app.Tree)
	}
}

type uxReportMissingError struct {
	id string
}

func (e *uxReportMissingError) Error() string {
	return l10n.Tr("error.ux_report_missing", e.id)
}
