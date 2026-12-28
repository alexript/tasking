package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	ActionLogic        ActionID = "logic.sources"
	ActionLogicClose   ActionID = "logic.close"
	ActionLogicSave    ActionID = "logic.save"
	ActionLogicSaveAll ActionID = "logic.save_all"
	ActionLogicCopy    ActionID = "logic.copy"
	ActionLogicReload  ActionID = "logic.reload"
	ActionLogicOutline ActionID = "logic.outline"
	ActionLogicNew     ActionID = "logic.new"
	ActionLogicSearch  ActionID = "logic.search"
	ActionLogicDiff    ActionID = "logic.diff"
	ActionLogicBack    ActionID = "logic.back"
	ActionLogicForward ActionID = "logic.forward"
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

	// buffers holds every open file; active is the buffer shown on the
	// current file page. Both pages are built once and reused: switching
	// buffers loads the buffer content instead of creating a new page.
	buffers *logicBufferSet
	active  *logicBuffer
	viewer  *logicFileViewer
	editor  *LogicEditorScreen

	// tabStarts remembers the rune offset of every tab label for mouse
	// hit-testing; it is rebuilt by renderTabs.
	tabStarts  []int
	navigation logicNavigationHistory
	reloadMu   sync.Mutex
	reloadWG   sync.WaitGroup
}

// logicFileViewer is the shared read-only viewer page: the text view, the
// definitions outline, and the buffer tab bar.
type logicFileViewer struct {
	view        *detailsPanel
	outline     *logicOutline
	outlineOpen bool
	tabs        *tview.TextView
	row         *tview.Flex
	flex        *tview.Flex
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
		ID:    ActionLogicSaveAll,
		Label: l10n.Tr("action.logic_save_all"),
		Keys:  []KeyBinding{{Key: tcell.KeyCtrlS, Mod: tcell.ModShift}},
		Available: func() bool {
			return a.mode == "logic" || a.mode == "logic-file" || a.mode == "logic-editor"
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
	}, {
		ID:    ActionLogicNew,
		Label: l10n.Tr("action.logic_new"),
		Keys:  []KeyBinding{runeBinding('n')},
		Available: func() bool {
			return a.mode == "logic"
		},
	}, {
		ID:    ActionLogicSearch,
		Label: l10n.Tr("action.logic_search"),
		Keys:  []KeyBinding{runeBinding('/')},
		Available: func() bool {
			return a.mode == "logic"
		},
	}, {
		ID:    ActionLogicDiagnostics,
		Label: l10n.Tr("action.logic_diagnostics"),
		Keys:  []KeyBinding{runeBinding('d')},
		Available: func() bool {
			return a.mode == "logic"
		},
	}, {
		ID:    ActionLogicReference,
		Label: l10n.Tr("action.logic_reference"),
		Keys:  []KeyBinding{runeBinding('p')},
		Available: func() bool {
			return a.mode == "logic" || a.mode == "logic-file" || a.mode == "logic-editor"
		},
	}, {
		ID:    ActionLogicBack,
		Label: l10n.Tr("action.logic_back"),
		Keys:  []KeyBinding{{Key: tcell.KeyLeft, Mod: tcell.ModAlt}},
		Available: func() bool {
			return a.mode == "logic-file" || a.mode == "logic-editor" || a.mode == "logic-reference" || a.mode == "logic-diagnostics"
		},
	}, {
		ID:    ActionLogicForward,
		Label: l10n.Tr("action.logic_forward"),
		Keys:  []KeyBinding{{Key: tcell.KeyRight, Mod: tcell.ModAlt}},
		Available: func() bool {
			return a.mode == "logic-file" || a.mode == "logic-editor" || a.mode == "logic-reference" || a.mode == "logic-diagnostics"
		},
	}, {
		ID:    ActionLogicDiff,
		Label: l10n.Tr("action.logic_diff"),
		Keys:  []KeyBinding{runeBinding('x')},
		Available: func() bool {
			return a.mode == "logic" || a.mode == "logic-file" || a.mode == "logic-editor"
		},
	}}); err != nil {
		panic(err)
	}
}

func (a *App) ShowLogicSources() *LogicSourcesScreen {
	screen := &LogicSourcesScreen{
		app: a, Layout: tview.NewFlex().SetDirection(tview.FlexRow),
		List: tview.NewList(), Footer: tview.NewTextView(),
		buffers: newLogicBufferSet(), navigation: newLogicNavigationHistory(defaultLogicNavigationLimit),
	}
	screen.List.SetBorder(true).SetTitle(a.symbolTitle(iconForAction(ActionLogic), l10n.Tr("tui.logic_sources")))
	screen.List.ShowSecondaryText(false)
	screen.Footer.SetText(l10n.Tr("tui.enter_open_esc_close"))
	screen.Layout.AddItem(&logicList{List: screen.List, screen: screen}, 0, 1, true).AddItem(screen.Footer, 1, 0, false)
	screen.List.SetSelectedFunc(func(index int, _, _ string, _ rune) { screen.OpenEntry(index) })
	screen.Layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlS && event.Modifiers()&tcell.ModShift != 0 {
			screen.SaveAll()
			return nil
		}
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'r' {
			screen.Reload()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'n' {
			screen.ShowCreateForm()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == '/' {
			screen.ShowLogicSearch()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'd' {
			a.ShowLogicDiagnostics()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'p' {
			a.ShowLogicReference()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'x' {
			screen.ShowLogicDiff()
			return nil
		}
		if event.Key() == tcell.KeyCtrlP {
			screen.ShowLogicQuickOpen()
			return nil
		}
		return event
	})
	a.activeLogicSources = screen
	screen.Refresh()
	a.Pages.AddAndSwitchToPage("logic", screen.Layout, true)
	a.Application.SetFocus(screen.List)
	a.logicRestoreOnce.Do(screen.restoreSession)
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
	s.refreshBuffers(report)
	if s.active == nil {
		return
	}
	if s.viewer != nil && s.app.activeLogicFile != nil {
		s.viewer.view.SetTitle(s.bufferTitle(s.active))
		s.viewer.view.SetText(highlightLisp(s.active.content, s.app.ColorTheme))
		s.viewer.outline.reload(s.active.content, s.annotationsFor(s.active))
	}
	if s.editor != nil && s.editor.buffer == s.active && !s.active.dirty {
		s.editor.loadBuffer(s.active)
	}
}

func (s *LogicSourcesScreen) refreshBuffers(report service.LogicSourceReport) {
	files := make(map[string]service.LogicSourceFile)
	for _, group := range report.Groups {
		for _, file := range group.Files {
			files[logicBufferKey(file.Layer, file.Name)] = file
		}
	}
	for _, buffer := range s.buffers.order {
		if buffer.dirty {
			continue
		}
		file := files[logicBufferKey(buffer.layer, buffer.name)]
		buffer.externalReload = buffer.content != file.Content
		if !buffer.externalReload {
			continue
		}
		buffer.content = file.Content
		buffer.savedContent = file.Content
		buffer.history.reset(file.Content)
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

// OpenEntry opens the entry at the given list index: personal and project
// files in the editor, the read-only built-in layer in the viewer.
func (s *LogicSourcesScreen) OpenEntry(index int) {
	if index >= 0 && index < len(s.entries) && !s.entries[index].header && s.entries[index].file.Layer != logic.LayerBuiltin {
		s.OpenEditorAt(index)
		return
	}
	s.OpenAt(index)
}

// OpenSelected opens the highlighted source file in the read-only viewer.
func (s *LogicSourcesScreen) OpenSelected() *detailsPanel {
	return s.OpenAt(s.List.GetCurrentItem())
}

// OpenAt opens the source file at the given list index in the read-only
// viewer page. See DocumentsScreen.OpenAt for why the index is passed
// explicitly from the selection callbacks.
func (s *LogicSourcesScreen) OpenAt(index int) *detailsPanel {
	file, ok := s.fileAt(index)
	if !ok {
		return nil
	}
	buffer := s.openBuffer(file)
	if buffer == nil {
		return nil
	}
	s.showInViewer(buffer)
	return s.viewer.view
}

// OpenEditorAt opens the personal-layer or project-layer source file at the
// given list index in the editor. Built-in entries stay read-only.
func (s *LogicSourcesScreen) OpenEditorAt(index int) *LogicEditorScreen {
	file, ok := s.fileAt(index)
	if !ok {
		return nil
	}
	if file.Layer == logic.LayerBuiltin {
		return nil
	}
	buffer := s.openBuffer(file)
	if buffer == nil {
		return nil
	}
	s.showInEditor(buffer)
	return s.editor
}

// fileAt resolves a list index to a source file, moving the selection off a
// layer header first.
func (s *LogicSourcesScreen) fileAt(index int) (service.LogicSourceFile, bool) {
	if index < 0 || index >= len(s.entries) {
		return service.LogicSourceFile{}, false
	}
	if s.entries[index].header {
		s.keepSelectionOnFiles()
		index = s.List.GetCurrentItem()
		if index < 0 || index >= len(s.entries) || s.entries[index].header {
			return service.LogicSourceFile{}, false
		}
	}
	return s.entries[index].file, true
}

// stashActive stores the view position (and the edited content, for the
// editor) of the currently shown buffer back into the buffer.
func (s *LogicSourcesScreen) stashActive() {
	if s.active == nil {
		return
	}
	if s.editor != nil && s.app.activeLogicEditor != nil && s.editor.buffer == s.active {
		s.editor.stashBuffer()
		return
	}
	if s.viewer != nil && s.app.activeLogicFile != nil {
		row, _ := s.viewer.view.GetScrollOffset()
		s.active.view.scrollRow = row
	}
}

// showBuffer routes one buffer to the editor (personal and project layers)
// or the read-only viewer (built-in layer).
func (s *LogicSourcesScreen) showBuffer(buffer *logicBuffer) {
	if buffer.layer != logic.LayerBuiltin {
		s.showInEditor(buffer)
		return
	}
	s.showInViewer(buffer)
}

// switchBuffer cycles the shown buffer in open order, wrapping around.
func (s *LogicSourcesScreen) switchBuffer(step int) {
	if s.active == nil {
		return
	}
	var next *logicBuffer
	if step < 0 {
		next = s.buffers.prev(s.active)
	} else {
		next = s.buffers.next(s.active)
	}
	if next != nil && next != s.active {
		s.showBuffer(next)
	}
}

// showInViewer shows one buffer in the shared read-only viewer page.
func (s *LogicSourcesScreen) showInViewer(buffer *logicBuffer) {
	s.stashActive()
	s.active = buffer
	if s.viewer == nil {
		s.buildViewer()
	}
	viewer := s.viewer
	viewer.view.SetTitle(s.bufferTitle(buffer))
	viewer.view.SetText(highlightLisp(buffer.content, s.app.ColorTheme))
	viewer.view.ScrollTo(buffer.view.scrollRow, 0)
	viewer.outline.reload(buffer.content, s.annotationsFor(buffer))
	s.renderTabs()
	s.app.Pages.SwitchToPage("logic-file")
	s.app.Application.SetFocus(viewer.view)
	s.app.activeLogicFile = viewer.view
	s.app.activeLogicEditor = nil
	s.recordCurrentNavigation()
	s.rememberSession()
}

// showInEditor shows one buffer in the shared editor page.
func (s *LogicSourcesScreen) showInEditor(buffer *logicBuffer) {
	s.stashActive()
	s.active = buffer
	if s.editor == nil {
		s.buildEditor()
	}
	s.editor.loadBuffer(buffer)
	s.renderTabs()
	s.app.Pages.SwitchToPage("logic-editor")
	s.app.Application.SetFocus(s.editor.Area)
	s.app.activeLogicEditor = s.editor
	s.app.activeLogicFile = nil
	s.recordCurrentNavigation()
	s.rememberSession()
}

// defAnnotation is the origin annotation of one definition of the shown
// file: whether an upper layer overrides it (and which), and whether the
// name is new relative to the built-in layer.
type defAnnotation struct {
	overridden bool
	byLayer    logic.Layer
	added      bool
}

// annotationsFor computes the origin annotations of one buffer's
// definitions from the service listing: a definition is overridden when the
// effective origin of its name lives in a higher layer, and added when the
// name is not defined by the built-in layer.
func (s *LogicSourcesScreen) annotationsFor(buffer *logicBuffer) map[string]defAnnotation {
	winner := make(map[string]logic.Layer)
	builtinDefined := make(map[string]bool)
	inFile := make(map[string]bool)
	for _, origin := range s.app.Service.LogicDefinitions() {
		if origin.Winner {
			winner[origin.Name] = origin.Layer
		}
		if origin.Layer == logic.LayerBuiltin {
			builtinDefined[origin.Name] = true
		}
		if origin.Layer == buffer.layer && origin.File == buffer.name {
			inFile[origin.Name] = true
		}
	}
	annotations := make(map[string]defAnnotation, len(inFile))
	for name := range inFile {
		annotation := defAnnotation{added: !builtinDefined[name]}
		if won, ok := winner[name]; ok && won > buffer.layer {
			annotation.overridden = true
			annotation.byLayer = won
		}
		annotations[name] = annotation
	}
	return annotations
}

// shadowingLayer returns the lowest layer above the buffer's layer that
// carries a source file with the same name, or false: the buffer's file is
// then shadowed, and its definitions apply only where the upper file does
// not override them by name.
func (s *LogicSourcesScreen) shadowingLayer(buffer *logicBuffer) (logic.Layer, bool) {
	for _, group := range s.app.Service.LogicSources().Groups {
		if group.Layer <= buffer.layer {
			continue
		}
		for _, file := range group.Files {
			if file.Name == buffer.name {
				return group.Layer, true
			}
		}
	}
	return logic.LayerBuiltin, false
}

// bufferTitle renders the viewer or editor title of one buffer, appending
// the shadow marker when an upper layer carries a file with the same name.
func (s *LogicSourcesScreen) bufferTitle(buffer *logicBuffer) string {
	title := l10n.Tr("tui.logic_source_title", logicLayerName(buffer.layer), tview.Escape(buffer.name))
	if layer, ok := s.shadowingLayer(buffer); ok {
		title += " " + l10n.Tr("tui.logic_shadowed", logicLayerName(layer))
	}
	if buffer.externalReload {
		title += " " + l10n.Tr("tui.logic_external_reload")
	}
	return s.app.symbolTitle(iconForAction(ActionLogic), title)
}

// logicSourcePath resolves the on-disk path of one writable-layer source
// file: the personal layer lives in the XDG config directory, the project
// layer in the project storage.
func (s *LogicSourcesScreen) logicSourcePath(layer logic.Layer, name string) string {
	if layer == logic.LayerProject {
		return filepath.Join(s.app.Service.Root(), storage.ProjectDirName, storage.LogicDirName, name)
	}
	return filepath.Join(logic.DefaultPersonalDir(), name)
}

// buildViewer creates the shared read-only viewer page with its tab bar and
// outline; showInViewer reuses it for every buffer.
func (s *LogicSourcesScreen) buildViewer() {
	view := tview.NewTextView().SetWrap(false).SetDynamicColors(true)
	viewer := &logicFileViewer{view: &detailsPanel{TextView: view}}
	viewer.outline = newLogicOutline("", l10n.Tr("tui.logic_outline_title"), l10n.Tr("tui.logic_no_definitions"), func(line int) {
		view.ScrollTo(line-1, 0)
		s.app.Application.SetFocus(view)
	})
	viewer.tabs = s.newTabBar()
	viewer.row = tview.NewFlex().AddItem(view, 0, 1, true)
	viewer.flex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(viewer.tabs, 1, 0, false).
		AddItem(viewer.row, 0, 1, true)
	viewer.flex.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlS && event.Modifiers()&tcell.ModShift != 0 {
			s.SaveAll()
			return nil
		}
		if event.Key() == tcell.KeyLeft && event.Modifiers()&tcell.ModAlt != 0 {
			s.navigateBack()
			return nil
		}
		if event.Key() == tcell.KeyRight && event.Modifiers()&tcell.ModAlt != 0 {
			s.navigateForward()
			return nil
		}
		if event.Key() == tcell.KeyEscape {
			if viewer.outlineOpen {
				s.toggleViewerOutline()
				return nil
			}
			s.closeFile()
			return nil
		}
		if event.Key() == tcell.KeyTab {
			s.switchBuffer(1)
			return nil
		}
		if event.Key() == tcell.KeyBacktab {
			s.switchBuffer(-1)
			return nil
		}
		if event.Key() == tcell.KeyCtrlP {
			s.ShowLogicQuickOpen()
			return nil
		}
		if event.Key() == tcell.KeyRune {
			switch event.Rune() {
			case 'r':
				s.Reload()
				return nil
			case 'c':
				if s.active != nil {
					s.copyToPersonal(service.LogicSourceFile{Layer: s.active.layer, Name: s.active.name, Content: s.active.content})
				}
				return nil
			case 'p':
				s.app.ShowLogicReference()
				return nil
			case 'o':
				s.toggleViewerOutline()
				return nil
			case 'x':
				s.ShowLogicDiff()
				return nil
			case 'g':
				row, column := viewer.view.GetScrollOffset()
				s.goToDefinition(row, column)
				return nil
			}
		}
		return event
	})
	s.viewer = viewer
	s.app.Pages.AddAndSwitchToPage("logic-file", viewer.flex, true)
}

// toggleViewerOutline shows or hides the definitions outline next to the
// viewer.
func (s *LogicSourcesScreen) toggleViewerOutline() {
	viewer := s.viewer
	if viewer == nil {
		return
	}
	if viewer.outlineOpen {
		viewer.row.RemoveItem(viewer.outline.List)
		viewer.outlineOpen = false
		s.app.Application.SetFocus(viewer.view)
		return
	}
	viewer.row.AddItem(viewer.outline.List, 32, 0, false)
	viewer.outlineOpen = true
	s.app.Application.SetFocus(viewer.outline.List)
}

// Reload reloads the logic layers off the UI event loop: an infinite loop
// or a stuck call in a user source burns its execution limit in the reload
// goroutine, never in the interface, and the report applies through the UI
// update queue when done.
func (s *LogicSourcesScreen) Reload() {
	if !s.app.running.Load() {
		report := s.app.Service.ReloadLogic()
		s.app.queueUpdate(func() { s.applyReload(report) })
		return
	}
	s.reloadWG.Add(1)
	go func() {
		defer s.reloadWG.Done()
		s.reloadMu.Lock()
		defer s.reloadMu.Unlock()
		report := s.app.Service.ReloadLogic()
		s.app.queueUpdate(func() { s.applyReload(report) })
	}()
}

func (s *LogicSourcesScreen) waitForReload() {
	s.reloadWG.Wait()
}

// applyReload refreshes the sources list and reports the outcome in the
// status line: loaded files and definitions per layer, the error count, and
// the hook-set change when it is not empty. It runs on the UI event loop.
func (s *LogicSourcesScreen) applyReload(report service.LogicReloadReport) {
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

// newTabBar creates the buffer tab bar. Clicking a tab switches to that
// buffer; the labels render in buffer open order with the active buffer in
// brackets and an asterisk on unsaved edits.
func (s *LogicSourcesScreen) newTabBar() *tview.TextView {
	bar := tview.NewTextView()
	bar.SetMouseCapture(func(action tview.MouseAction, event *tcell.EventMouse) (tview.MouseAction, *tcell.EventMouse) {
		if action == tview.MouseLeftClick {
			x, _ := event.Position()
			if index := s.tabIndexAt(x); index >= 0 {
				s.showBuffer(s.buffers.list()[index])
			}
			return tview.MouseConsumed, nil
		}
		return action, event
	})
	return bar
}

// renderTabs redraws the tab bar of every open file page from the buffer
// set. It remembers the rune offset of every label for mouse hit-testing.
func (s *LogicSourcesScreen) renderTabs() {
	buffers := s.buffers.list()
	if len(buffers) == 0 {
		return
	}
	var text strings.Builder
	s.tabStarts = s.tabStarts[:0]
	offset := 0
	for _, buffer := range buffers {
		s.tabStarts = append(s.tabStarts, offset)
		label := " " + buffer.label() + " "
		if buffer == s.active {
			label = "[" + strings.TrimSpace(label) + "]"
		}
		offset += len([]rune(label))
		text.WriteString(label)
	}
	for _, bar := range s.tabBars() {
		bar.SetText(text.String())
	}
}

func (s *LogicSourcesScreen) tabBars() []*tview.TextView {
	var bars []*tview.TextView
	if s.viewer != nil {
		bars = append(bars, s.viewer.tabs)
	}
	if s.editor != nil {
		bars = append(bars, s.editor.tabs)
	}
	return bars
}

// tabIndexAt maps an x position in the tab bar to a buffer index, or -1.
func (s *LogicSourcesScreen) tabIndexAt(x int) int {
	if x < 0 {
		return -1
	}
	buffers := s.buffers.list()
	for index, start := range s.tabStarts {
		end := 1 << 30
		if index+1 < len(s.tabStarts) {
			end = s.tabStarts[index+1]
		}
		if x >= start && x < end && index < len(buffers) {
			return index
		}
	}
	return -1
}

func (s *LogicSourcesScreen) closeFile() {
	s.stashActive()
	s.app.activeLogicFile = nil
	if s.viewer != nil {
		s.app.Pages.RemovePage("logic-file")
		s.viewer = nil
	}
	s.app.Pages.SwitchToPage("logic")
	s.app.Application.SetFocus(s.List)
	s.rememberSession()
}

func (s *LogicSourcesScreen) Close() {
	s.rememberSession()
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
