package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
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
	Controls       *tview.Form
	kind           *tview.DropDown
	state          *tview.DropDown
	parent         *tview.InputField
	minPriority    *tview.InputField
	maxPriority    *tview.InputField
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
		ID: ActionSearch, Label: "search", Keys: []KeyBinding{runeBinding('/')}, Run: func() { a.ShowSearch() },
	}); err != nil {
		panic(err)
	}
}

func (a *App) ShowSearch() *SearchScreen {
	screen := &SearchScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Query: tview.NewInputField(), Controls: tview.NewForm(), kind: tview.NewDropDown(),
		state: tview.NewDropDown(), parent: tview.NewInputField(), minPriority: tview.NewInputField(),
		maxPriority: tview.NewInputField(), createdFrom: tview.NewInputField(), createdTo: tview.NewInputField(),
		updatedFrom: tview.NewInputField(), updatedTo: tview.NewInputField(),
		completedFrom: tview.NewInputField(), completedTo: tview.NewInputField(),
		group: tview.NewDropDown(), sort: tview.NewDropDown(),
		descending: tview.NewCheckbox(), includeDeleted: tview.NewCheckbox(),
		Results: NewMouseTable(), Preview: tview.NewTextView(),
	}
	screen.Query.SetLabel("Fuzzy: ").SetChangedFunc(func(string) { screen.Refresh() })
	refresh := func(string, int) { screen.Refresh() }
	screen.kind.SetLabel("Kind: ").SetOptions([]string{"all", "epic", "story", "task", "subtask", "bug"}, refresh)
	screen.state.SetLabel("State: ").SetOptions([]string{"all", "open", "ready", "blocked", "done", "deleted"}, refresh)
	screen.parent.SetLabel("Parent ID: ").SetChangedFunc(func(string) { screen.Refresh() })
	screen.minPriority.SetLabel("Min priority: ").SetChangedFunc(func(string) { screen.Refresh() })
	screen.maxPriority.SetLabel("Max priority: ").SetChangedFunc(func(string) { screen.Refresh() })
	dateFields := []struct {
		field *tview.InputField
		label string
	}{
		{screen.createdFrom, "Created from (RFC3339): "},
		{screen.createdTo, "Created to (RFC3339): "},
		{screen.updatedFrom, "Updated from (RFC3339): "},
		{screen.updatedTo, "Updated to (RFC3339): "},
		{screen.completedFrom, "Completed from (RFC3339): "},
		{screen.completedTo, "Completed to (RFC3339): "},
	}
	for _, item := range dateFields {
		item.field.SetLabel(item.label).SetChangedFunc(func(string) { screen.Refresh() })
	}
	screen.group.SetLabel("Group: ").SetOptions([]string{"none", "parent", "kind", "state", "priority"}, refresh)
	screen.sort.SetLabel("Sort: ").SetOptions([]string{"relevance", "priority", "title", "id", "created", "updated", "dependencies"}, refresh)
	screen.group.SetCurrentOption(max(indexOf([]string{"none", "parent", "kind", "state", "priority"}, a.Config.String("search.group")), 0))
	screen.sort.SetCurrentOption(max(indexOf([]string{"relevance", "priority", "title", "id", "created", "updated", "dependencies"}, a.Config.String("search.sort")), 0))
	screen.descending.SetLabel("Descending: ").SetChangedFunc(func(bool) { screen.Refresh() })
	screen.includeDeleted.SetLabel("Include deleted: ").SetChangedFunc(func(bool) { screen.Refresh() })
	for _, item := range []tview.FormItem{
		screen.kind, screen.state, screen.parent, screen.minPriority, screen.maxPriority,
		screen.createdFrom, screen.createdTo, screen.updatedFrom, screen.updatedTo, screen.completedFrom, screen.completedTo,
		screen.group, screen.sort, screen.descending, screen.includeDeleted,
	} {
		screen.Controls.AddFormItem(item)
	}
	screen.Controls.SetBorder(true).SetTitle(" Filters and view ")
	a.styleForm(screen.Controls)
	screen.Results.SetBorder(true)
	screen.Results.SetTitle(" Results ")
	screen.Results.SetSelectable(true, false)
	screen.Results.SetFixed(1, 0)
	screen.Results.SetSelectionChangedFunc(func(row, _ int) { screen.preview(row) })
	screen.Results.SetSelectedFunc(func(row, _ int) { screen.OpenRow(row) })
	screen.Results.SetMouseActivateFunc(func(row, _ int) { screen.OpenRow(row) })
	screen.Preview.SetBorder(true)
	screen.Preview.SetTitle(" Preview ")
	screen.Preview.SetWrap(true)
	screen.Preview.SetDynamicColors(true)
	body := tview.NewFlex().
		AddItem(screen.Controls, 45, 0, true).
		AddItem(screen.Results, 0, 1, false).
		AddItem(screen.Preview, 0, 1, false)
	screen.Layout.AddItem(screen.Query, 1, 0, true).AddItem(body, 0, 1, false).
		AddItem(tview.NewTextView().SetText(" Enter open · Esc close "), 1, 0, false)
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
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
		s.showFilterError("created", err)
		return
	}
	updated, err := searchDateRange(s.updatedFrom.GetText(), s.updatedTo.GetText())
	if err != nil {
		s.showFilterError("updated", err)
		return
	}
	completed, err := searchDateRange(s.completedFrom.GetText(), s.completedTo.GetText())
	if err != nil {
		s.showFilterError("completed", err)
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
	filter.MinPriority = parsePriorityFilter(s.minPriority.GetText())
	filter.MaxPriority = parsePriorityFilter(s.maxPriority.GetText())
	groupIndex, _ := s.group.GetCurrentOption()
	sortIndex, _ := s.sort.GetCurrentOption()
	s.result = s.app.Service.Search(service.SearchInput{
		Pattern: s.Query.GetText(), Filter: filter,
		Sort: query.SortSpec{
			Field:      []query.SortField{query.SortRelevance, query.SortPriority, query.SortTitle, query.SortID, query.SortCreated, query.SortUpdated, query.SortDependencies}[max(sortIndex, 0)],
			Descending: s.descending.IsChecked(),
		},
		Group: query.GroupOptions{Field: []query.GroupField{query.GroupNone, query.GroupParent, query.GroupKind, query.GroupState, query.GroupPriority}[max(groupIndex, 0)]},
		Limit: s.app.configInt("search.limit"),
	})
	s.renderResults()
}

func (s *SearchScreen) showFilterError(name string, err error) {
	s.result = service.SearchResult{}
	s.Results.Clear()
	s.rowResults = map[int]int{}
	s.Preview.SetText(fmt.Sprintf("Invalid %s date range: %v", name, err))
}

func (s *SearchScreen) renderResults() {
	s.Results.Clear()
	s.rowResults = map[int]int{}
	for column, title := range []string{"Kind", "Title", "Priority", "State", "ID"} {
		s.Results.SetCell(0, column, tview.NewTableCell(title).SetTextColor(s.app.ColorTheme.Highlight).SetSelectable(false))
	}
	entities := s.app.Service.Entities()
	row := 1
	flatIndex := 0
	for _, group := range s.result.Groups {
		if len(s.result.Groups) > 1 || group.Key != "" {
			s.Results.SetCell(row, 0, tview.NewTableCell("["+group.Key+"]").SetTextColor(s.app.ColorTheme.Accent).SetSelectable(false))
			row++
		}
		for _, result := range group.Results {
			entity := result.Entity
			state := domain.EntityState(entities, entity.ID)
			s.Results.SetCell(row, 0, tview.NewTableCell(string(entity.Kind)).SetTextColor(s.app.ColorTheme.KindColor(string(entity.Kind))))
			s.Results.SetCellSimple(row, 1, highlightTitle(result, s.app.ColorTheme.Highlight))
			s.Results.SetCell(row, 2, tview.NewTableCell(strconv.FormatInt(entity.Priority, 10)).SetTextColor(s.app.ColorTheme.Muted))
			s.Results.SetCell(row, 3, tview.NewTableCell(string(state)).SetTextColor(s.app.ColorTheme.StateColor(string(state))))
			s.Results.SetCellSimple(row, 4, highlightText(string(entity.ID), result.Highlights[query.MatchID], s.app.ColorTheme.Highlight))
			s.rowResults[row] = flatIndex
			row++
			flatIndex++
		}
	}
	if row > 1 {
		s.Results.Select(1, 0)
		s.preview(1)
	} else {
		s.Preview.SetText("No results")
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
	description := highlightText(entity.Description, result.Highlights[query.MatchDescription], s.app.ColorTheme.Highlight)
	s.Preview.SetText(fmt.Sprintf("%s\n\n%s · %s · priority %d\n\n%s", tview.Escape(entity.Title), entity.ID, entity.Kind, entity.Priority, description))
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
		return nil, fmt.Errorf("%q must be an RFC3339 timestamp", value)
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
