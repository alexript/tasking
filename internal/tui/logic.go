package tui

import (
	"fmt"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	ActionLogic        ActionID = "logic.sources"
	ActionLogicClose   ActionID = "logic.close"
	ActionLogicSave    ActionID = "logic.save"
	ActionLogicCopy    ActionID = "logic.copy"
	ActionLogicReload  ActionID = "logic.reload"
	ActionLogicOutline ActionID = "logic.outline"
)

// logicSourceEntry is one row of the sources list: either a layer header
// (with the file count) or one source file of that layer.
type logicSourceEntry struct {
	header bool
	file   service.LogicSourceFile
}

type LogicSourcesScreen struct {
	app     *App
	Layout  *tview.Flex
	List    *tview.List
	Footer  *tview.TextView
	entries []logicSourceEntry
}

// logicList wraps the sources list and moves the selection off the layer
// headers before every draw. tview assigns the new index after the changed
// callback runs, so a correction from inside the callback would be
// overwritten; correcting at draw time keeps keyboard and mouse navigation
// alike on file rows.
type logicList struct {
	*tview.List
	screen *LogicSourcesScreen
}

func (l *logicList) Draw(screen tcell.Screen) {
	l.screen.keepSelectionOnFiles()
	l.List.Draw(screen)
}

func (a *App) registerLogicAction() {
	if err := a.Actions.Register(Action{ID: ActionLogic, Label: l10n.Tr("action.logic"), Keys: []KeyBinding{runeBinding('l')}, Run: func() {
		a.ShowLogicSources()
	}}); err != nil {
		panic(err)
	}
	if err := a.Actions.RegisterScreenBindings([]ScreenBinding{{
		ID:    ActionLogicClose,
		Label: l10n.Tr("action.close"),
		Keys:  []KeyBinding{{Key: tcell.KeyEscape}},
		Available: func() bool {
			return a.mode == "logic" || a.mode == "logic-file" || a.mode == "logic-editor"
		},
	}, {
		ID:    ActionLogicSave,
		Label: l10n.Tr("action.logic_save"),
		Keys:  []KeyBinding{{Key: tcell.KeyCtrlS}},
		Available: func() bool {
			return a.mode == "logic-editor"
		},
	}, {
		ID:    ActionLogicCopy,
		Label: l10n.Tr("action.logic_copy"),
		Keys:  []KeyBinding{runeBinding('c')},
		Available: func() bool {
			return a.mode == "logic-file"
		},
	}, {
		ID:    ActionLogicReload,
		Label: l10n.Tr("action.logic_reload"),
		Keys:  []KeyBinding{runeBinding('r')},
		Available: func() bool {
			return a.mode == "logic" || a.mode == "logic-file" || a.mode == "logic-editor"
		},
	}, {
		ID:    ActionLogicOutline,
		Label: l10n.Tr("action.logic_outline"),
		Keys:  []KeyBinding{runeBinding('o')},
		Available: func() bool {
			return a.mode == "logic-file" || a.mode == "logic-editor"
		},
	}}); err != nil {
		panic(err)
	}
}

func (a *App) ShowLogicSources() *LogicSourcesScreen {
	screen := &LogicSourcesScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		List: tview.NewList(), Footer: tview.NewTextView(),
	}
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionLogic), l10n.Tr("tui.logic_sources")))
	screen.List.ShowSecondaryText(false)
	screen.Footer.SetText(l10n.Tr("tui.enter_open_esc_close"))
	screen.Layout.AddItem(&logicList{List: screen.List, screen: screen}, 0, 1, true).AddItem(screen.Footer, 1, 0, false)
	screen.List.SetSelectedFunc(func(index int, _, _ string, _ rune) { screen.OpenEntry(index) })
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'r' {
			screen.Reload()
			return nil
		}
		return event
	})
	a.activeLogicSources = screen
	screen.Refresh()
	a.Pages.AddAndSwitchToPage("logic", screen.Layout, true)
	a.Application.SetFocus(screen.List)
	return screen
}

// Refresh reloads the source listing from the service. It runs on the UI
// event loop like every other mutation of the primitives.
func (s *LogicSourcesScreen) Refresh() {
	report := s.app.Service.LogicSources()
	s.entries = nil
	s.List.Clear()
	for _, group := range report.Groups {
		s.entries = append(s.entries, logicSourceEntry{header: true, file: service.LogicSourceFile{Layer: group.Layer}})
		for _, file := range group.Files {
			s.entries = append(s.entries, logicSourceEntry{file: file})
		}
		s.List.AddItem(logicLayerLabel(group.Layer, len(group.Files)), "", 0, nil)
		for _, file := range group.Files {
			s.List.AddItem("  "+file.Name, "", 0, nil)
		}
	}
	for index, entry := range s.entries {
		if !entry.header {
			s.List.SetCurrentItem(index)
			break
		}
	}
}

// keepSelectionOnFiles moves the selection to the nearest file row when it
// sits on a layer header (including from a mouse click). Headers are never
// the last row: the built-in layer always lists at least one file below
// the first header, so the backward scan is only a guard.
func (s *LogicSourcesScreen) keepSelectionOnFiles() {
	index := s.List.GetCurrentItem()
	if index < 0 || index >= len(s.entries) || !s.entries[index].header {
		return
	}
	for next := index + 1; next < len(s.entries); next++ {
		if !s.entries[next].header {
			s.List.SetCurrentItem(next)
			return
		}
	}
	for previous := index - 1; previous >= 0; previous-- {
		if !s.entries[previous].header {
			s.List.SetCurrentItem(previous)
			return
		}
	}
}

// OpenEntry opens the entry at the given list index: personal-layer files
// in the editor, everything else in the read-only viewer.
func (s *LogicSourcesScreen) OpenEntry(index int) {
	if index >= 0 && index < len(s.entries) && !s.entries[index].header && s.entries[index].file.Layer == logic.LayerPersonal {
		s.OpenEditorAt(index)
		return
	}
	s.OpenAt(index)
}

// OpenSelected opens the highlighted source file in the read-only viewer.
func (s *LogicSourcesScreen) OpenSelected() *detailsPanel {
	return s.OpenAt(s.List.GetCurrentItem())
}

// OpenAt opens the source file at the given list index in a read-only
// viewer page. See DocumentsScreen.OpenAt for why the index is passed
// explicitly from the selection callbacks.
func (s *LogicSourcesScreen) OpenAt(index int) *detailsPanel {
	if index < 0 || index >= len(s.entries) {
		return nil
	}
	if s.entries[index].header {
		s.keepSelectionOnFiles()
		index = s.List.GetCurrentItem()
		if index < 0 || index >= len(s.entries) || s.entries[index].header {
			return nil
		}
	}
	file := s.entries[index].file
	view := tview.NewTextView().SetWrap(false).SetDynamicColors(true)
	title := l10n.Tr("tui.logic_source_title", logicLayerName(file.Layer), tview.Escape(file.Name))
	view.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionLogic), title))
	panel := &detailsPanel{TextView: view}
	panel.SetText(tview.Escape(file.Content))
	outlineOpen := false
	var outline *logicOutline
	var flex *tview.Flex
	toggleOutline := func() {
		if outline == nil {
			outline = newLogicOutline(file.Content, l10n.Tr("tui.logic_outline_title"), l10n.Tr("tui.logic_no_definitions"), func(line int) {
				view.ScrollTo(line-1, 0)
				s.app.Application.SetFocus(view)
			})
		}
		if outlineOpen {
			flex.RemoveItem(outline.List)
			outlineOpen = false
			s.app.Application.SetFocus(view)
			return
		}
		flex.AddItem(outline.List, 32, 0, false)
		outlineOpen = true
		s.app.Application.SetFocus(outline.List)
	}
	closeOutline := func() {
		if outlineOpen {
			flex.RemoveItem(outline.List)
			outlineOpen = false
			s.app.Application.SetFocus(view)
		}
	}
	flex = tview.NewFlex().AddItem(view, 0, 1, true)
	flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			if outlineOpen {
				closeOutline()
				return nil
			}
			s.closeFile()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'r' {
			s.Reload()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'c' {
			s.copyToPersonal(file)
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'o' {
			toggleOutline()
			return nil
		}
		return event
	})
	s.app.activeLogicFile = panel
	s.app.Pages.AddAndSwitchToPage("logic-file", flex, true)
	s.app.Application.SetFocus(view)
	return panel
}

// Reload reloads the logic layers through the service and reports the
// outcome in the status line: loaded files and definitions per layer, the
// error count, and the hook-set change when it is not empty. The sources
// list refreshes from the same reload.
func (s *LogicSourcesScreen) Reload() {
	report := s.app.Service.ReloadLogic()
	s.Refresh()
	files, definitions := 0, 0
	for _, layer := range report.Layers {
		files += len(layer.Files)
		definitions += len(layer.Definitions)
	}
	message := l10n.Tr("tui.logic_reloaded", files, definitions, len(report.Diagnostics))
	if added, removed := hookDelta(report.HooksBefore, report.HooksAfter); added > 0 || removed > 0 {
		message += " " + l10n.Tr("tui.logic_hooks_changed", added, removed)
	}
	s.app.Status.SetText(message)
}

// hookDelta counts the hooks that appeared and disappeared between two
// active hook sets. Both inputs are sorted.
func hookDelta(before, after []string) (added, removed int) {
	beforeSet := make(map[string]bool, len(before))
	for _, name := range before {
		beforeSet[name] = true
	}
	afterSet := make(map[string]bool, len(after))
	for _, name := range after {
		afterSet[name] = true
		if !beforeSet[name] {
			added++
		}
	}
	for _, name := range before {
		if !afterSet[name] {
			removed++
		}
	}
	return added, removed
}

// copyToPersonal copies the viewed built-in or project source into the
// personal layer and opens the copy in the editor as a starting point.
// An existing personal file with the same name reports a version conflict
// instead of being overwritten.
func (s *LogicSourcesScreen) copyToPersonal(file service.LogicSourceFile) {
	if _, err := s.app.Service.CopyLogicSourceToPersonal(file.Layer, file.Name); err != nil {
		s.app.setError(err)
		return
	}
	s.app.Status.SetText(l10n.Tr("tui.logic_copied", file.Name))
	s.Refresh()
	s.openPersonal(file.Name, file.Content)
}

// openPersonal opens a personal-layer file in the editor by name.
func (s *LogicSourcesScreen) openPersonal(name, content string) {
	for index, entry := range s.entries {
		if !entry.header && entry.file.Layer == logic.LayerPersonal && entry.file.Name == name {
			s.OpenEditorAt(index)
			return
		}
	}
}

func (s *LogicSourcesScreen) closeFile() {
	s.app.activeLogicFile = nil
	s.app.Pages.RemovePage("logic-file")
	s.app.Pages.SwitchToPage("logic")
	s.app.Application.SetFocus(s.List)
}

func (s *LogicSourcesScreen) Close() {
	s.app.activeLogicSources = nil
	s.app.activeLogicFile = nil
	s.app.activeLogicEditor = nil
	s.app.Pages.RemovePage("logic-editor")
	s.app.Pages.RemovePage("logic-file")
	s.app.Pages.RemovePage("logic")
	s.app.Pages.SwitchToPage("main")
	s.app.Application.SetFocus(s.app.Tree)
}

// logicLayerName returns the localized display name of one source layer.
func logicLayerName(layer logic.Layer) string {
	switch layer {
	case logic.LayerBuiltin:
		return l10n.Tr("tui.logic_layer_builtin")
	case logic.LayerPersonal:
		return l10n.Tr("tui.logic_layer_personal")
	case logic.LayerProject:
		return l10n.Tr("tui.logic_layer_project")
	}
	return layer.String()
}

// logicLayerLabel renders a layer header row with its file count.
func logicLayerLabel(layer logic.Layer, count int) string {
	return fmt.Sprintf("%s (%d)", logicLayerName(layer), count)
}
