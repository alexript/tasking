package tui

import (
	"path"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/sahilm/fuzzy"
)

const ActionUXResources ActionID = "ux.resources"

// uxResourceGroups fixes the display order of resource kinds in the browser;
// every kind forms one group and resources inside a group keep the
// deterministic path order delivered by the service.
var uxResourceGroups = []ux.ResourceKind{ux.ResourcePersona, ux.ResourceScenario, ux.ResourceSkill, ux.ResourceBaseline}

type UXResourcesScreen struct {
	app     *App
	Layout  *tview.Flex
	Filter  *tview.InputField
	List    *tview.List
	Preview *tview.TextView
	Footer  *tview.TextView

	summaries []service.UXResourceSummary
	refs      *ux.References
	filter    string
}

func (a *App) registerUXResourcesAction() {
	if err := a.Actions.Register(Action{
		ID: ActionUXResources, Label: l10n.Tr("action.ux_resources"), Keys: []KeyBinding{runeBinding('U')},
		Run: func() { a.ShowUXResources() },
	}); err != nil {
		panic(err)
	}
}

func (a *App) ShowUXResources() *UXResourcesScreen {
	screen := &UXResourcesScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Filter: tview.NewInputField(), List: tview.NewList(), Preview: tview.NewTextView(), Footer: tview.NewTextView(),
	}
	screen.Filter.SetLabel(a.actionText(ActionUXResources, l10n.Tr("tui.fuzzy"))).SetChangedFunc(func(text string) {
		screen.filter = text
		screen.Refresh()
	})
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXResources), l10n.Tr("tui.ux_resources")))
	screen.List.SetChangedFunc(func(index int, _, _ string, _ rune) { screen.previewAt(index) })
	screen.List.SetSelectedFunc(func(index int, _, _ string, _ rune) { screen.OpenAt(index) })
	screen.Preview.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXResources), l10n.Tr("tui.preview")))
	screen.Preview.SetWrap(true)
	screen.Preview.SetDynamicColors(true)
	screen.Footer.SetText(l10n.Tr("tui.ux_resources_footer"))
	body := tview.NewFlex().AddItem(screen.List, 0, 1, true).AddItem(screen.Preview, 0, 2, false)
	screen.Layout.AddItem(screen.Filter, 1, 0, true).AddItem(body, 0, 1, true).AddItem(screen.Footer, 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch {
		case event.Key() == tcell.KeyInsert:
			screen.createSelected()
			return nil
		case event.Key() == tcell.KeyEscape:
			screen.Close()
			return nil
		case event.Key() == tcell.KeyRune && event.Rune() == 'v' && a.Application.GetFocus() != screen.Filter:
			screen.showRelations()
			return nil
		case event.Key() == tcell.KeyDown && a.Application.GetFocus() == screen.Filter:
			a.Application.SetFocus(screen.List)
			return nil
		case event.Key() == tcell.KeyUp && a.Application.GetFocus() == screen.List:
			if screen.List.GetCurrentItem() == 0 {
				a.Application.SetFocus(screen.Filter)
				return nil
			}
		}
		return event
	})
	screen.Refresh()
	a.activeUXResources = screen
	a.Pages.AddAndSwitchToPage("ux-resources", screen.Layout, true)
	a.Application.SetFocus(screen.Filter)
	return screen
}

func (s *UXResourcesScreen) Close() {
	if s.app.activeUXRelations != nil {
		s.app.activeUXRelations.Close()
	}
	s.app.activeUXResources = nil
	s.app.Pages.RemovePage("ux-resources")
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}

func (s *UXResourcesScreen) Refresh() {
	all := dedupeBaselineArtifacts(s.app.Service.ListUXResources(true))
	s.summaries = filterUXResourceSummaries(all, s.filter)
	s.refs, _ = s.app.Service.UXReferences()
	s.List.Clear()
	for _, summary := range s.summaries {
		secondary := uxResourceGroupLabel(summary.Kind) + " · " + summary.Path
		s.List.AddItem(tview.Escape(uxResourceLabel(summary)), tview.Escape(secondary), 0, nil)
	}
	if len(s.summaries) == 0 {
		s.Preview.SetText(l10n.Tr("tui.ux_no_resources"))
		return
	}
	s.List.SetCurrentItem(0)
	s.previewAt(0)
}

// summaryAt returns the resource summary at the given list index. Selection
// callbacks fire before tview moves the current item, so they must pass the
// index explicitly instead of reading GetCurrentItem.
func (s *UXResourcesScreen) summaryAt(index int) (service.UXResourceSummary, bool) {
	if index < 0 || index >= len(s.summaries) {
		return service.UXResourceSummary{}, false
	}
	return s.summaries[index], true
}

func (s *UXResourcesScreen) selected() (service.UXResourceSummary, bool) {
	return s.summaryAt(s.List.GetCurrentItem())
}

func (s *UXResourcesScreen) preview() {
	s.previewAt(s.List.GetCurrentItem())
}

func (s *UXResourcesScreen) previewAt(index int) {
	summary, ok := s.summaryAt(index)
	if !ok {
		s.Preview.SetText(l10n.Tr("tui.ux_no_resources"))
		return
	}
	if summary.Kind == ux.ResourceBaseline {
		if text := s.baselinePreview(summary); text != "" {
			s.Preview.SetText(text)
			return
		}
	}
	snapshot, err := s.app.Service.ReadUXResource(summary.Path)
	if err != nil {
		s.app.setError(err)
		return
	}
	var text strings.Builder
	text.WriteString(l10n.Tr("tui.ux_id", uxResourceIDOrName(summary)))
	text.WriteString("\n")
	text.WriteString(l10n.Tr("tui.ux_path", summary.Path))
	text.WriteString("\n")
	text.WriteString(l10n.Tr("tui.ux_version", uxResourceVersionText(snapshot.Version)))
	if summary.Archived {
		text.WriteString(l10n.Tr("tui.ux_archived"))
	}
	text.WriteString("\n")
	text.WriteString(l10n.Tr("tui.ux_relations", strings.Join(s.relations(summary), ", ")))
	text.WriteString("\n\n")
	text.WriteString(uxResourceExcerpt(snapshot.Content))
	s.Preview.SetText(text.String())
}

// showRelations opens the relation list of the selected persona, scenario or
// baseline; skills carry no persisted relations, so the key does nothing.
func (s *UXResourcesScreen) showRelations() {
	summary, ok := s.selected()
	if !ok {
		return
	}
	switch summary.Kind {
	case ux.ResourcePersona, ux.ResourceScenario, ux.ResourceBaseline:
		s.app.ShowUXRelations(summary)
	}
}

// relations lists the references of the resource: for personas and scenarios
// the baselines and report runs using them with the pinned versions, for
// baselines the pinned resources, the source report and its replays.
func (s *UXResourcesScreen) relations(summary service.UXResourceSummary) []string {
	refs := s.refs
	var related []string
	switch summary.Kind {
	case ux.ResourcePersona, ux.ResourceScenario:
		id := uxResourceIDOrName(summary)
		for _, usage := range refs.Usages(summary.Kind, id) {
			line := uxRelationUsageTitle(usage) + " · " + uxRelationVersions(usage.ScenarioID, usage.ScenarioVersion, usage.FixtureVersion, usage.RulesVersion)
			if usage.ReplayOf != "" {
				line += " · " + l10n.Tr("tui.ux_rel_replay_of", usage.ReplayOf)
			}
			related = append(related, line)
		}
	case ux.ResourceBaseline:
		if info, ok := refs.Baseline(uxResourceIDOrName(summary)); ok {
			if info.PersonaID != "" {
				related = append(related, uxRelationGroup(ux.ResourcePersona, info.PersonaID))
			}
			if info.ScenarioID != "" {
				related = append(related, uxRelationGroup(ux.ResourceScenario, uxRelationVersions(info.ScenarioID, info.ScenarioVersion, info.FixtureVersion, info.RulesVersion)))
			}
			if info.ReportID != "" {
				related = append(related, uxRelationReport(info.ReportID))
				if replays := refs.ReplaysOfReport(info.ReportID); len(replays) > 0 {
					related = append(related, l10n.Tr("tui.ux_rel_replays", strings.Join(replays, ", ")))
				}
			}
		}
	}
	if len(related) == 0 {
		return []string{l10n.Tr("tui.ux_no_relations")}
	}
	return related
}

func uxRelationUsageTitle(usage ux.ReferenceUsage) string {
	if usage.Source == ux.ReferenceBaseline {
		return uxRelationGroup(ux.ResourceBaseline, usage.Name)
	}
	return uxRelationReport(usage.Name)
}

// uxRelationGroup composes a group label with the following text without the
// padding spaces of the localized label.
func uxRelationGroup(kind ux.ResourceKind, text string) string {
	return strings.TrimSpace(uxResourceGroupLabel(kind)) + " " + text
}

// uxRelationReport names a report without the padding of the localized label.
func uxRelationReport(id string) string {
	return strings.TrimSpace(l10n.Tr("tui.ux_rel_report", id))
}

func uxRelationVersions(scenarioID string, scenarioVersion, fixtureVersion, rulesVersion int) string {
	return l10n.Tr("tui.ux_rel_versions", scenarioID, scenarioVersion, fixtureVersion, rulesVersion)
}

// OpenSelected opens the highlighted resource.
func (s *UXResourcesScreen) OpenSelected() {
	s.OpenAt(s.List.GetCurrentItem())
}

// OpenAt opens the resource at the given list index; see summaryAt for why
// selection callbacks pass the index explicitly.
func (s *UXResourcesScreen) OpenAt(index int) {
	summary, ok := s.summaryAt(index)
	if !ok {
		return
	}
	switch summary.Kind {
	case ux.ResourcePersona:
		if _, err := s.app.ShowPersonaForm(summary.Path); err != nil {
			s.app.setError(err)
		}
		return
	case ux.ResourceScenario:
		if _, err := s.app.ShowScenarioForm(summary.Path); err != nil {
			s.app.setError(err)
		}
		return
	case ux.ResourceBaseline:
		if _, err := s.app.ShowUXBaseline(uxResourceIDOrName(summary)); err != nil {
			s.app.setError(err)
		}
		return
	}
	if _, err := s.app.ShowResourceEditor(summary.Path); err != nil {
		s.app.setError(err)
	}
}

// createSelected opens the creation editor for the kind of the selected
// resource group; personas use the structured persona form.
func (s *UXResourcesScreen) createSelected() {
	kind := ux.ResourcePersona
	if summary, ok := s.selected(); ok {
		kind = summary.Kind
	}
	switch kind {
	case ux.ResourcePersona:
		if _, err := s.app.ShowPersonaCreate(); err != nil {
			s.app.setError(err)
		}
		return
	case ux.ResourceScenario:
		if _, err := s.app.ShowScenarioCreate(); err != nil {
			s.app.setError(err)
		}
		return
	case ux.ResourceBaseline:
		s.app.ShowUXBaselineCreate()
		return
	}
	if _, err := s.app.ShowResourceCreate(kind); err != nil {
		s.app.setError(err)
	}
}

func uxResourceLabel(summary service.UXResourceSummary) string {
	label := uxResourceIDOrName(summary)
	if summary.Archived {
		label += l10n.Tr("tui.ux_archived")
	}
	return label
}

func uxResourceGroupLabel(kind ux.ResourceKind) string {
	return l10n.Tr("tui.ux_group_" + string(kind))
}

func uxResourceIDOrName(summary service.UXResourceSummary) string {
	if summary.ID != "" {
		return summary.ID
	}
	base := path.Base(summary.Path)
	if extension := path.Ext(base); extension != "" {
		base = strings.TrimSuffix(base, extension)
	}
	return base
}

func uxResourceVersionText(version storage.Version) string {
	if !version.Exists || version.Digest == "" {
		return "-"
	}
	if len(version.Digest) > 12 {
		return version.Digest[:12]
	}
	return version.Digest
}

func uxResourceExcerpt(content []byte) string {
	lines := strings.Split(strings.TrimRight(string(content), "\n"), "\n")
	const maxLines = 20
	if len(lines) > maxLines {
		lines = append(lines[:maxLines:maxLines], "…")
	}
	for index, line := range lines {
		lines[index] = strings.TrimRight(line, " \t")
	}
	return strings.Join(lines, "\n")
}

func filterUXResourceSummaries(all []service.UXResourceSummary, pattern string) []service.UXResourceSummary {
	pattern = strings.TrimSpace(pattern)
	selected := make([]service.UXResourceSummary, 0, len(all))
	for _, kind := range uxResourceGroups {
		var group []service.UXResourceSummary
		for _, summary := range all {
			if summary.Kind == kind {
				group = append(group, summary)
			}
		}
		if len(group) == 0 {
			continue
		}
		if pattern == "" {
			selected = append(selected, group...)
			continue
		}
		matched := make([]bool, len(group))
		for _, match := range fuzzy.FindFrom(pattern, uxResourceSource{group: group}) {
			matched[match.Index] = true
		}
		for index, summary := range group {
			if matched[index] {
				selected = append(selected, summary)
			}
		}
	}
	return selected
}

type uxResourceSource struct {
	group []service.UXResourceSummary
}

func (s uxResourceSource) String(index int) string {
	summary := s.group[index]
	return string(summary.Kind) + " " + uxResourceIDOrName(summary) + " " + summary.Path
}

func (s uxResourceSource) Len() int { return len(s.group) }
