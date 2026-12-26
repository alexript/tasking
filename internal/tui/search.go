package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionSearch ActionID = "search.open"

type SearchScreen struct {
	app            *App
	Layout         *tview.Flex
	Query          *tview.InputField
	Controls       *focusedForm
	kind           *tview.DropDown
	state          *tview.DropDown
	hasChildren    *tview.DropDown
	parent         *tview.InputField
	minPriority    *tview.InputField
	maxPriority    *tview.InputField
	limit          *tview.InputField
	createdFrom    *tview.InputField
	createdTo      *tview.InputField
	updatedFrom    *tview.InputField
	updatedTo      *tview.InputField
	completedFrom  *tview.InputField
	completedTo    *tview.InputField
	group          *tview.DropDown
	sort           *tview.DropDown
	descending     *tview.Checkbox
	includeDeleted *tview.Checkbox
	Results        *MouseTable
	Preview        *tview.TextView
	result         service.SearchResult
	rowResults     map[int]int
}

func (a *App) registerSearchAction() {
	if err := a.Actions.Register(Action{
		ID: ActionSearch, Label: l10n.Tr("action.search"), Keys: []KeyBinding{runeBinding('/')}, Run: func() { a.ShowSearch() },
	}); err != nil {
		panic(err)
	}
}

func (a *App) ShowSearch() *SearchScreen {
	screen := &SearchScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Query: tview.NewInputField(), Controls: newFocusedForm(a), kind: tview.NewDropDown(),
		state: tview.NewDropDown(), hasChildren: tview.NewDropDown(), parent: tview.NewInputField(), minPriority: tview.NewInputField(),
		maxPriority: tview.NewInputField(), limit: tview.NewInputField(), createdFrom: tview.NewInputField(), createdTo: tview.NewInputField(),
		updatedFrom: tview.NewInputField(), updatedTo: tview.NewInputField(),
		completedFrom: tview.NewInputField(), completedTo: tview.NewInputField(),
		group: tview.NewDropDown(), sort: tview.NewDropDown(),
		descending: tview.NewCheckbox(), includeDeleted: tview.NewCheckbox(),
		Results: NewMouseTable(), Preview: tview.NewTextView(),
	}
	screen.Query.SetLabel(a.actionText(ActionSearch, l10n.Tr("tui.fuzzy"))).SetChangedFunc(func(string) { screen.Refresh() })
	refresh := func(string, int) { screen.Refresh() }
	screen.kind.SetLabel(l10n.Tr("tui.kind")+" ").SetOptions(append([]string{l10n.Tr("tui.all")}, localizedKindOptions()...), refresh)
	screen.state.SetLabel(l10n.Tr("tui.state")+" ").SetOptions([]string{l10n.Tr("tui.all"), stateLabel(domain.StateOpen), stateLabel(domain.StateReady), stateLabel(domain.StateBlocked), stateLabel(domain.StateDone), stateLabel(domain.StateDeleted)}, refresh)
	screen.hasChildren.SetLabel(l10n.Tr("tui.has_children")).SetOptions([]string{l10n.Tr("tui.all"), l10n.Tr("tui.with_children"), l10n.Tr("tui.without_children")}, refresh)
	screen.parent.SetLabel(l10n.Tr("tui.parent_id")).SetChangedFunc(func(string) { screen.Refresh() })
	screen.minPriority.SetLabel(l10n.Tr("tui.min_priority")).SetChangedFunc(func(string) { screen.Refresh() })
	screen.maxPriority.SetLabel(l10n.Tr("tui.max_priority")).SetChangedFunc(func(string) { screen.Refresh() })
	screen.limit.SetLabel(l10n.Tr("tui.search_limit")).SetText(strconv.Itoa(a.configInt("search.limit"))).SetChangedFunc(func(string) { screen.Refresh() })
	dateFields := []struct {
		field *tview.InputField
		label string
	}{
		{screen.createdFrom, l10n.Tr("tui.created_from")},
		{screen.createdTo, l10n.Tr("tui.created_to")},
		{screen.updatedFrom, l10n.Tr("tui.updated_from")},
		{screen.updatedTo, l10n.Tr("tui.updated_to")},
		{screen.completedFrom, l10n.Tr("tui.completed_from")},
		{screen.completedTo, l10n.Tr("tui.completed_to")},
	}
	for _, item := range dateFields {
		item.field.SetLabel(item.label).SetChangedFunc(func(string) { screen.Refresh() })
	}
	screen.group.SetLabel(l10n.Tr("tui.group")).SetOptions(localizedGroupOptions(), refresh)
	screen.sort.SetLabel(l10n.Tr("tui.sort")).SetOptions(localizedSortOptions(), refresh)
	screen.group.SetCurrentOption(max(indexOf([]string{"none", "parent", "kind", "state", "priority"}, a.Config.String("search.group")), 0))
	screen.sort.SetCurrentOption(max(indexOf([]string{"relevance", "priority", "title", "id", "created", "updated", "dependencies"}, a.Config.String("search.sort")), 0))
	screen.descending.SetLabel(l10n.Tr("tui.descending")).SetChangedFunc(func(bool) { screen.Refresh() })
	screen.includeDeleted.SetLabel(l10n.Tr("tui.include_deleted")).SetChangedFunc(func(bool) { screen.Refresh() })
	for _, item := range []tview.FormItem{
		screen.kind, screen.state, screen.hasChildren, screen.parent, screen.minPriority, screen.maxPriority,
		screen.createdFrom, screen.createdTo, screen.updatedFrom, screen.updatedTo, screen.completedFrom, screen.completedTo,
		screen.group, screen.sort, screen.descending, screen.includeDeleted, screen.limit,
	} {
		screen.Controls.AddFormItem(a.formItem(item))
	}
	screen.Controls.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionSearch), l10n.Tr("tui.filters")))
	screen.Results.SetBorder(true)
	screen.Results.SetTitle(a.symbolTitle(iconForAction(ActionSearch), l10n.Tr("tui.results")))
	screen.Results.SetSelectable(true, false)
	screen.Results.SetFixed(1, 0)
	screen.Results.SetSelectionChangedFunc(func(row, _ int) { screen.preview(row) })
	screen.Results.SetSelectedFunc(func(row, _ int) { screen.OpenRow(row) })
	screen.Results.SetMouseActivateFunc(func(row, _ int) { screen.OpenRow(row) })
	screen.Preview.SetBorder(true)
	screen.Preview.SetTitle(a.symbolTitle(kindIcons[domain.KindStory], l10n.Tr("tui.preview")))
	screen.Preview.SetWrap(true)
	screen.Preview.SetDynamicColors(true)
	body := tview.NewFlex().
		AddItem(screen.Controls, 45, 0, true).
		AddItem(screen.Results, 0, 1, false).
		AddItem(screen.Preview, 0, 1, false)
	screen.Layout.AddItem(screen.Query, 1, 0, true).AddItem(body, 0, 1, false).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.enter_open_esc_close")), 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		focus := baseFormPrimitive(a.Application.GetFocus())
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyDown, tcell.KeyEnter:
			if focus == screen.Query {
				if event.Key() == tcell.KeyEnter && screen.openTopResult() {
					return nil
				}
				a.Application.SetFocus(screen.Controls)
				return nil
			}
			if focus == screen.limit && event.Key() != tcell.KeyEnter {
				a.Application.SetFocus(screen.Results)
				return nil
			}
			if focus == screen.Results && event.Key() == tcell.KeyTab {
				a.Application.SetFocus(screen.Query)
				return nil
			}
		case tcell.KeyBacktab:
			if focus == screen.Query {
				a.Application.SetFocus(screen.Results)
				return nil
			}
			if focus == screen.kind {
				a.Application.SetFocus(screen.Query)
				return nil
			}
			if focus == screen.Results {
				a.Application.SetFocus(screen.limit)
				return nil
			}
		}
		return event
	})
	a.activeSearch = screen
	a.Pages.AddAndSwitchToPage("search", screen.Layout, true)
	a.Application.SetFocus(screen.Query)
	screen.Refresh()
	return screen
}

func (s *SearchScreen) Refresh() {
	created, err := searchDateRange(s.createdFrom.GetText(), s.createdTo.GetText())
	if err != nil {
		s.showFilterError(fmt.Errorf("%s", l10n.Tr("tui.invalid_date_range", l10n.Tr("tui.created"), err)))
		return
	}
	updated, err := searchDateRange(s.updatedFrom.GetText(), s.updatedTo.GetText())
	if err != nil {
		s.showFilterError(fmt.Errorf("%s", l10n.Tr("tui.invalid_date_range", l10n.Tr("tui.updated"), err)))
		return
	}
	completed, err := searchDateRange(s.completedFrom.GetText(), s.completedTo.GetText())
	if err != nil {
		s.showFilterError(fmt.Errorf("%s", l10n.Tr("tui.invalid_date_range", l10n.Tr("tui.completed"), err)))
		return
	}
	filter := query.Filter{
		ParentID: domain.ID(strings.TrimSpace(s.parent.GetText())), IncludeDeleted: s.includeDeleted.IsChecked(),
		Created: created, Updated: updated, Completed: completed,
	}
	if index, _ := s.kind.GetCurrentOption(); index > 0 {
		filter.Kinds = []domain.Kind{domain.Kind([]string{"epic", "story", "task", "subtask", "bug"}[index-1])}
	}
	if index, _ := s.state.GetCurrentOption(); index > 0 {
		filter.States = []domain.State{domain.State([]string{"open", "ready", "blocked", "done", "deleted"}[index-1])}
	}
	if index, _ := s.hasChildren.GetCurrentOption(); index > 0 {
		value := index == 1
		filter.HasChildren = &value
	}
	filter.MinPriority = parsePriorityFilter(s.minPriority.GetText())
	filter.MaxPriority = parsePriorityFilter(s.maxPriority.GetText())
	limit, err := searchLimitValue(s.limit.GetText(), s.app.configInt("search.limit"))
	if err != nil {
		s.showFilterError(err)
		return
	}
	sortIndex, _ := s.sort.GetCurrentOption()
	s.result = s.app.Service.Search(service.SearchInput{
		Pattern: s.Query.GetText(), Filter: filter,
		Sort: query.SortSpec{
			Field:      []query.SortField{query.SortRelevance, query.SortPriority, query.SortTitle, query.SortID, query.SortCreated, query.SortUpdated, query.SortDependencies}[max(sortIndex, 0)],
			Descending: s.descending.IsChecked(),
		},
		Group: query.GroupOptions{Field: s.groupField()},
		Limit: limit,
	})
	s.renderResults()
}

func (s *SearchScreen) showFilterError(err error) {
	s.result = service.SearchResult{}
	s.Results.Clear()
	s.rowResults = map[int]int{}
	s.Preview.SetText(err.Error())
}

// searchGroupHeaderMaxWidth caps the group header cell so a long parent title
// cannot squeeze the result columns.
const searchGroupHeaderMaxWidth = 24

func (s *SearchScreen) groupField() query.GroupField {
	index, _ := s.group.GetCurrentOption()
	return []query.GroupField{query.GroupNone, query.GroupParent, query.GroupKind, query.GroupState, query.GroupPriority}[max(index, 0)]
}

// groupHeaderLabel translates a group key into a display label: parent groups
// show the parent entity title, kind and state groups their localized labels.
func (s *SearchScreen) groupHeaderLabel(key string, entities map[domain.ID]*domain.Entity) string {
	switch s.groupField() {
	case query.GroupParent:
		if entity, ok := entities[domain.ID(key)]; ok {
			return entity.Title
		}
		return key
	case query.GroupKind:
		return kindLabel(domain.Kind(key))
	case query.GroupState:
		return stateLabel(domain.State(key))
	default:
		return key
	}
}

func (s *SearchScreen) renderResults() {
	s.Results.Clear()
	s.rowResults = map[int]int{}
	columns := []string{strings.TrimSuffix(l10n.Tr("tui.kind"), ":"), strings.TrimSuffix(l10n.Tr("tui.title"), ": "), strings.TrimSuffix(l10n.Tr("tui.priority"), ":"), strings.TrimSuffix(l10n.Tr("tui.state"), ":"), strings.TrimSuffix(l10n.Tr("tui.id"), ":")}
	for column, title := range columns {
		s.Results.SetCell(0, column, tview.NewTableCell(title).SetTextColor(s.app.ColorTheme.Highlight).SetSelectable(false))
	}
	entities := s.app.Service.Entities()
	row := 1
	flatIndex := 0
	firstResult := -1
	for _, group := range s.result.Groups {
		if len(s.result.Groups) > 1 || group.Key != "" {
			header := tview.Escape("[" + s.groupHeaderLabel(group.Key, entities) + "]")
			s.Results.SetCell(row, 0, tview.NewTableCell(header).SetTextColor(s.app.ColorTheme.Accent).SetSelectable(false).SetMaxWidth(searchGroupHeaderMaxWidth))
			for column := 1; column < len(columns); column++ {
				s.Results.SetCell(row, column, tview.NewTableCell("").SetSelectable(false))
			}
			row++
		}
		for _, result := range group.Results {
			entity := result.Entity
			state := domain.EntityState(entities, entity.ID)
			s.Results.SetCell(row, 0, tview.NewTableCell(kindLabel(entity.Kind)).SetTextColor(s.app.ColorTheme.KindColor(string(entity.Kind))))
			s.Results.SetCellSimple(row, 1, highlightTitle(result, s.app.ColorTheme.Highlight))
			s.Results.SetCell(row, 2, tview.NewTableCell(strconv.FormatInt(entity.Priority, 10)).SetTextColor(s.app.ColorTheme.Muted))
			s.Results.SetCell(row, 3, tview.NewTableCell(stateLabel(state)).SetTextColor(s.app.ColorTheme.StateColor(string(state))))
			s.Results.SetCellSimple(row, 4, highlightText(string(entity.ID), result.Highlights[query.MatchID], s.app.ColorTheme.Highlight))
			s.rowResults[row] = flatIndex
			if firstResult == -1 {
				firstResult = row
			}
			row++
			flatIndex++
		}
	}
	if firstResult >= 0 {
		s.Results.Select(firstResult, 0)
		s.preview(firstResult)
	} else {
		s.Preview.SetText(l10n.Tr("tui.no_results"))
	}
}

func (s *SearchScreen) preview(row int) {
	index, ok := s.rowResults[row]
	if !ok {
		s.Preview.SetText("")
		return
	}
	result := s.flattenedResult(index)
	if result == nil {
		return
	}
	entity := result.Entity
	description := entity.Description
	if highlights := result.Highlights[query.MatchDescription]; len(highlights) > 0 {
		description = highlightText(description, highlights, s.app.ColorTheme.Highlight)
	} else {
		description = renderMarkdown(description, textViewWidth(s.Preview), s.app.ColorTheme)
	}
	s.Preview.SetText(fmt.Sprintf("%s\n\n%s · %s · %s %d\n\n%s", tview.Escape(entity.Title), entity.ID, kindLabel(entity.Kind), l10n.Tr("tui.priority_label"), entity.Priority, description))
}

// openTopResult opens the first visible search result in the main tree and
// reports whether a result was available to open.
func (s *SearchScreen) openTopResult() bool {
	top := -1
	for row := range s.rowResults {
		if top == -1 || row < top {
			top = row
		}
	}
	if top == -1 {
		return false
	}
	s.OpenRow(top)
	return true
}

func (s *SearchScreen) OpenRow(row int) {
	index, ok := s.rowResults[row]
	if !ok {
		return
	}
	result := s.flattenedResult(index)
	if result == nil {
		return
	}
	id := result.Entity.ID
	s.Close()
	s.app.Refresh()
	s.app.selectNode(id)
}

func (s *SearchScreen) flattenedResult(index int) *query.Result {
	for _, group := range s.result.Groups {
		if index < len(group.Results) {
			return &group.Results[index]
		}
		index -= len(group.Results)
	}
	return nil
}

func (s *SearchScreen) Close() {
	s.app.activeSearch = nil
	s.app.Pages.RemovePage("search")
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}

func searchDateRange(fromValue, toValue string) (query.DateRange, error) {
	from, err := searchDateBoundary(fromValue)
	if err != nil {
		return query.DateRange{}, err
	}
	to, err := searchDateBoundary(toValue)
	if err != nil {
		return query.DateRange{}, err
	}
	return query.DateRange{From: from, To: to}, nil
}

func searchDateBoundary(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, fmt.Errorf("%s", l10n.Tr("tui.rfc3339", value))
	}
	return &parsed, nil
}

func parsePriorityFilter(value string) *int64 {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	priority, err := strconv.ParseInt(value, 10, 64)
	if err != nil || priority < 0 {
		return nil
	}
	return &priority
}

// searchLimitValue parses the limit filter; an empty value falls back to the
// configured search.limit so the field only overrides the default when set.
func searchLimitValue(value string, fallback int) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 0 {
		return 0, fmt.Errorf("%s", l10n.Tr("error.search_limit"))
	}
	return limit, nil
}

func highlightTitle(result query.Result, highlight tcell.Color) string {
	return highlightText(result.Entity.Title, result.Highlights[query.MatchTitle], highlight)
}

func highlightText(text string, highlights []int, highlight tcell.Color) string {
	indexes := map[int]bool{}
	for _, index := range highlights {
		indexes[index] = true
	}
	colorTag := theme.ColorTag(highlight)
	var output strings.Builder
	for index, char := range []rune(text) {
		text := tview.Escape(string(char))
		if indexes[index] {
			output.WriteString("[" + colorTag + "]")
			output.WriteString(text)
			output.WriteString("[-]")
		} else {
			output.WriteString(text)
		}
	}
	return output.String()
}
