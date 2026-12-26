package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/query"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionDependencies ActionID = "entity.dependencies"

type DependencyEditor struct {
	app        *App
	entityID   domain.ID
	Layout     *tview.Flex
	Search     *tview.InputField
	Candidates *tview.List
	Current    *tview.List
	Summary    *tview.TextView
	matches    []query.Result
	currentIDs []domain.ID
	version    storage.Version
}

func (a *App) registerDependencyAction() {
	if err := a.Actions.Register(Action{
		ID: ActionDependencies, Label: l10n.Tr("action.dependencies"), Keys: []KeyBinding{runeBinding('D')},
		Run: func() {
			if a.selected != "" {
				a.ShowDependencies(a.selected)
			}
		},
	}); err != nil {
		panic(err)
	}
}

func (a *App) ShowDependencies(id domain.ID) *DependencyEditor {
	editor := &DependencyEditor{
		app: a, entityID: id, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		Search: tview.NewInputField(), Candidates: tview.NewList(), Current: tview.NewList(),
		Summary: tview.NewTextView(),
	}
	editor.version, _ = a.Service.Version(id)
	editor.Search.SetLabel(a.actionText(ActionSearch, l10n.Tr("tui.fuzzy"))).SetChangedFunc(func(string) { editor.refreshCandidates() }).
		SetDoneFunc(func(key tcell.Key) {
			if key == tcell.KeyEnter {
				_ = editor.AddSelected()
			}
		})
	editor.Candidates.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDependencies), l10n.Tr("tui.candidates")))
	editor.Current.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDependencies), l10n.Tr("tui.current_dependencies")))
	editor.Summary.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionDependencies), l10n.Tr("tui.relations")))
	lists := tview.NewFlex().AddItem(editor.Candidates, 0, 1, false).AddItem(editor.Current, 0, 1, false)
	editor.Layout.AddItem(editor.Search, 1, 0, true).
		AddItem(lists, 0, 1, false).
		AddItem(editor.Summary, 8, 0, false).
		AddItem(tview.NewTextView().SetText(l10n.Tr("tui.dependencies_footer")), 1, 0, false)
	editor.Candidates.SetSelectedFunc(func(index int, _, _ string, _ rune) { _ = editor.AddCandidateAt(index) })
	editor.Current.SetSelectedFunc(func(index int, _, _ string, _ rune) { _ = editor.RemoveCurrentAt(index) })
	editor.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			editor.Close()
			return nil
		}
		switch a.Application.GetFocus() {
		case editor.Search:
			if event.Key() == tcell.KeyDown || event.Key() == tcell.KeyTab {
				a.Application.SetFocus(editor.Candidates)
				return nil
			}
			return event
		case editor.Candidates:
			if event.Key() == tcell.KeyTab {
				a.Application.SetFocus(editor.Current)
				return nil
			}
			if event.Key() == tcell.KeyBacktab {
				a.Application.SetFocus(editor.Search)
				return nil
			}
		case editor.Current:
			if event.Key() == tcell.KeyTab {
				a.Application.SetFocus(editor.Search)
				return nil
			}
			if event.Key() == tcell.KeyBacktab {
				a.Application.SetFocus(editor.Candidates)
				return nil
			}
		}
		if acceptsRuneInput(a.Application.GetFocus()) {
			return event
		}
		focused := a.Application.GetFocus()
		if event.Key() == tcell.KeyRune && event.Rune() == 'a' {
			if focused == editor.Candidates {
				_ = editor.AddSelected()
			}
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'r' {
			switch focused {
			case editor.Candidates:
				_ = editor.RemoveHighlightedCandidate()
			case editor.Current:
				_ = editor.RemoveSelected()
			}
			return nil
		}
		return event
	})
	editor.refreshCandidates()
	editor.refreshCurrent()
	a.activeDependencies = editor
	a.Pages.AddAndSwitchToPage("dependencies", editor.Layout, true)
	a.Application.SetFocus(editor.Search)
	return editor
}

// AddSelected adds the highlighted candidate to the entity dependencies.
func (e *DependencyEditor) AddSelected() error {
	return e.AddCandidateAt(e.Candidates.GetCurrentItem())
}

// AddCandidateAt adds the candidate at the given list index. Mouse selections
// fire before tview moves the current item, so selection callbacks must act on
// the passed index instead of GetCurrentItem.
func (e *DependencyEditor) AddCandidateAt(index int) error {
	if index < 0 || index >= len(e.matches) {
		return nil
	}
	id := e.matches[index].Entity.ID
	if err := e.app.Service.AddDependenciesWithVersion(context.Background(), e.entityID, []domain.ID{id}, &e.version); err != nil {
		e.app.setError(err)
		return err
	}
	e.version, _ = e.app.Service.Version(e.entityID)
	e.refreshCandidates()
	e.refreshCurrent()
	e.app.Refresh()
	return nil
}

// RemoveSelected removes the highlighted dependency from the entity.
func (e *DependencyEditor) RemoveSelected() error {
	return e.RemoveCurrentAt(e.Current.GetCurrentItem())
}

// RemoveCurrentAt removes the dependency at the given list index; see
// AddCandidateAt for why mouse selection callbacks use the passed index.
func (e *DependencyEditor) RemoveCurrentAt(index int) error {
	if index < 0 || index >= len(e.currentIDs) {
		return nil
	}
	return e.removeDependency(e.currentIDs[index])
}

// RemoveHighlightedCandidate drops the highlighted candidate from the entity
// dependencies. It is a no-op when the candidate is not a current dependency,
// so the key always acts on the row the user is looking at.
func (e *DependencyEditor) RemoveHighlightedCandidate() error {
	index := e.Candidates.GetCurrentItem()
	if index < 0 || index >= len(e.matches) {
		return nil
	}
	id := e.matches[index].Entity.ID
	for _, current := range e.currentIDs {
		if current == id {
			return e.removeDependency(id)
		}
	}
	return nil
}

func (e *DependencyEditor) removeDependency(id domain.ID) error {
	if err := e.app.Service.RemoveDependenciesWithVersion(context.Background(), e.entityID, []domain.ID{id}, &e.version); err != nil {
		e.app.setError(err)
		return err
	}
	e.version, _ = e.app.Service.Version(e.entityID)
	e.refreshCandidates()
	e.refreshCurrent()
	e.app.Refresh()
	return nil
}

func (e *DependencyEditor) Close() {
	e.app.activeDependencies = nil
	e.app.Pages.RemovePage("dependencies")
	e.app.Pages.SwitchToPage("main")
	e.app.Application.SetFocus(e.app.Tree)
}

func (e *DependencyEditor) refreshCandidates() {
	entities := e.app.Service.Entities()
	filtered := query.FilterEntities(entities, query.Filter{Kinds: []domain.Kind{domain.KindTask, domain.KindSubtask, domain.KindBug}})
	e.matches = query.Fuzzy(filtered, e.Search.GetText())
	e.Candidates.Clear()
	for _, match := range e.matches {
		entity := match.Entity
		e.Candidates.AddItem(fmt.Sprintf("%s %s", kindLabel(entity.Kind), entity.Title), string(entity.ID), 0, nil)
	}
	e.Candidates.SetCurrentItem(0)
}

func (e *DependencyEditor) refreshCurrent() {
	entity, err := e.app.Service.Get(e.entityID)
	if err != nil {
		return
	}
	entities := e.app.Service.Entities()
	e.Current.Clear()
	e.currentIDs = append([]domain.ID(nil), entity.DependsOn...)
	for _, id := range e.currentIDs {
		title := l10n.Tr("tui.missing")
		if dependency := entities[id]; dependency != nil {
			title = dependency.Title
		}
		e.Current.AddItem(title, string(id), 0, nil)
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "%s: %d\n", l10n.Tr("tui.depends_on"), len(e.currentIDs))
	for _, id := range e.currentIDs {
		fmt.Fprintf(&summary, "- %s\n", id)
	}
	summary.WriteString(l10n.Tr("tui.blocks") + ":\n")
	for _, id := range domain.Blocks(entities, e.entityID) {
		fmt.Fprintf(&summary, "- %s %s\n", id, entities[id].Title)
	}
	e.Summary.SetText(summary.String())
}
