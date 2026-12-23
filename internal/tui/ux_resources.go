package tui

import (
	"encoding/json"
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
	screen.List.SetChangedFunc(func(int, string, string, rune) { screen.preview() })
	screen.List.SetSelectedFunc(func(int, string, string, rune) { screen.OpenSelected() })
	screen.Preview.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionUXResources), l10n.Tr("tui.preview")))
	screen.Preview.SetWrap(true)
	screen.Preview.SetDynamicColors(true)
	screen.Footer.SetText(l10n.Tr("tui.enter_open_esc_close"))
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
	s.app.activeUXResources = nil
	s.app.Pages.RemovePage("ux-resources")
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}

func (s *UXResourcesScreen) Refresh() {
	all := dedupeBaselineArtifacts(s.app.Service.ListUXResources(true))
	s.summaries = filterUXResourceSummaries(all, s.filter)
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
	s.preview()
}

func (s *UXResourcesScreen) selected() (service.UXResourceSummary, bool) {
	index := s.List.GetCurrentItem()
	if index < 0 || index >= len(s.summaries) {
		return service.UXResourceSummary{}, false
	}
	return s.summaries[index], true
}

func (s *UXResourcesScreen) preview() {
	summary, ok := s.selected()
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

func (s *UXResourcesScreen) relations(summary service.UXResourceSummary) []string {
	usages := s.baselineUsages()
	var related []string
	switch summary.Kind {
	case ux.ResourcePersona:
		related = uxResourceNames(usages.byPersona, summary.ID)
	case ux.ResourceScenario:
		related = uxResourceNames(usages.byScenario, summary.ID)
	case ux.ResourceBaseline:
		for _, usage := range usages.baselines {
			if usage.path == summary.Path {
				if usage.personaID != "" {
					related = append(related, strings.TrimSpace(uxResourceGroupLabel(ux.ResourcePersona))+" "+usage.personaID)
				}
				if usage.scenarioID != "" {
					related = append(related, strings.TrimSpace(uxResourceGroupLabel(ux.ResourceScenario))+" "+usage.scenarioID)
				}
			}
		}
	}
	if len(related) == 0 {
		return []string{l10n.Tr("tui.ux_no_relations")}
	}
	return related
}

type uxResourceBaselineUsage struct {
	path       string
	personaID  string
	scenarioID string
}

type uxResourceUsages struct {
	baselines  []uxResourceBaselineUsage
	byPersona  map[string][]string
	byScenario map[string][]string
}

func (s *UXResourcesScreen) baselineUsages() uxResourceUsages {
	usages := uxResourceUsages{byPersona: map[string][]string{}, byScenario: map[string][]string{}}
	for _, summary := range s.app.Service.ListUXResources(true) {
		if summary.Kind != ux.ResourceBaseline {
			continue
		}
		var baseline ux.Baseline
		snapshot, err := s.app.Service.ReadUXResource(summary.Path)
		if err != nil || json.Unmarshal(snapshot.Content, &baseline) != nil {
			continue
		}
		name := strings.TrimSuffix(path.Base(summary.Path), path.Ext(summary.Path))
		usage := uxResourceBaselineUsage{path: summary.Path, personaID: baseline.Report.PersonaID, scenarioID: baseline.Report.ScenarioID}
		usages.baselines = append(usages.baselines, usage)
		if baseline.Report.PersonaID != "" {
			usages.byPersona[baseline.Report.PersonaID] = append(usages.byPersona[baseline.Report.PersonaID], name)
		}
		if baseline.Report.ScenarioID != "" {
			usages.byScenario[baseline.Report.ScenarioID] = append(usages.byScenario[baseline.Report.ScenarioID], name)
		}
	}
	return usages
}

func uxResourceNames(index map[string][]string, id string) []string {
	return index[id]
}

func (s *UXResourcesScreen) OpenSelected() {
	summary, ok := s.selected()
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
