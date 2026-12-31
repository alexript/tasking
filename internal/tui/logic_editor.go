package tui

import (
	"errors"

	"github.com/alexript/tasking/internal/gomacs"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// LogicEditorScreen edits one personal-layer or project-layer logic
// source in the shared editor page: built-in sources ship inside the
// binary and stay read-only. The page is shared: switching buffers loads
// the buffer content into the same text area, keeping every buffer's
// cursor position and dirty state.
type LogicEditorScreen struct {
	app             *App
	sources         *LogicSourcesScreen
	Area            *tview.TextArea
	layout          *tview.Flex
	row             *tview.Flex
	tabs            *logicTabBar
	outline         *logicOutline
	gomacsMgr       *gomacs.BufferManager
	gomacsColorized map[*gomacs.EditorBuffer]bool

	outlineOpen   bool
	loading       bool
	pendingCursor int // byte offset restored at the next draw; -1 when none
	version       storage.Version

	buffer *logicBuffer
}

// logicEditorField wraps the editor text area and applies a pending cursor
// restore at draw time: the area lays out its lines only while drawing, so
// a Select before the first draw of new content cannot position the cursor.
type logicEditorField struct {
	*tview.TextArea
	editor *LogicEditorScreen
}

func (f *logicEditorField) Draw(screen tcell.Screen) {
	f.TextArea.Draw(screen)
	if f.editor.pendingCursor >= 0 {
		offset := f.editor.pendingCursor
		f.editor.pendingCursor = -1
		f.TextArea.Select(offset, offset)
		f.TextArea.Draw(screen)
		f.editor.sources.rememberSession()
	}
	f.highlightLisp(screen)
}

// buildEditor creates the shared editor page with its tab bar and outline;
// showInEditor reuses it for every personal-layer buffer.
func (s *LogicSourcesScreen) buildEditor() {
	editor := &LogicEditorScreen{app: s.app, sources: s, pendingCursor: -1}
	editor.Area = tview.NewTextArea()
	editor.Area.SetWrap(false)
	editor.Area.SetChangedFunc(func() {
		if editor.loading || editor.buffer == nil {
			return
		}
		content := editor.Area.GetText()
		editor.buffer.content = content
		row, byteCol := editor.areaCursorLineAndByteColumn()
		editor.buffer.view.cursorLine = row
		editor.buffer.view.cursorColumn = byteCol
		editor.buffer.history.record(content, row)
		editor.buffer.dirty = content != editor.buffer.savedContent
		editor.syncGomacsFromHost()
		editor.sources.renderTabs()
	})
	editor.outline = newLogicOutline(s.app, "", l10n.Tr("tui.logic_outline_title"), l10n.Tr("tui.logic_no_definitions"), editor.jumpToLine)
	editor.tabs = s.newTabBar()
	editor.row = tview.NewFlex().AddItem(&logicEditorField{TextArea: editor.Area, editor: editor}, 0, 1, true)
	editor.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(editor.tabs, 1, 0, false).
		AddItem(editor.row, 0, 1, true)
	editor.layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if (event.Key() == tcell.KeyCtrlS || (event.Key() == tcell.KeyRune && event.Rune() == 'S' && event.Modifiers()&tcell.ModCtrl != 0)) && event.Modifiers()&tcell.ModShift != 0 {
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
			if editor.outlineOpen {
				editor.ToggleOutline()
				return nil
			}
			editor.requestClose()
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
		if event.Key() == tcell.KeyCtrlS {
			editor.Save()
			return nil
		}
		if event.Key() == tcell.KeyCtrlP {
			s.ShowLogicQuickOpen()
			return nil
		}
		if event.Key() == tcell.KeyCtrlG {
			editor.ShowGoto()
			return nil
		}
		if event.Key() == tcell.KeyCtrlZ {
			editor.Undo()
			return nil
		}
		if event.Key() == tcell.KeyCtrlY {
			editor.Redo()
			return nil
		}
		if event.Key() == tcell.KeyRune {
			switch event.Rune() {
			case 'r':
				s.Reload()
				return nil
			case 'p':
				s.app.ShowLogicReference()
				return nil
			case 'o':
				editor.ToggleOutline()
				return nil
			case 'x':
				s.ShowLogicDiff()
				return nil
			case 'g':
				editor.pullGomacsContentFromBuffer()
				row, column := editor.cursorLineAndRuneColumn()
				s.goToDefinition(row, column)
				return nil
			}
		}
		return event
	})
	s.editor = editor
	s.app.Pages.AddAndSwitchToPage("logic-editor", editor.layout, true)
}

// loadBuffer shows one buffer in the shared editor page, restoring its
// cursor position.
func (s *LogicEditorScreen) loadBuffer(buffer *logicBuffer) {
	s.buffer = buffer
	s.version = buffer.version
	if !s.version.Exists {
		path := s.sources.logicSourcePath(buffer.layer, buffer.name)
		if version, err := storage.FileVersion(path); err == nil {
			s.version = version
		}
	}
	buffer.version = s.version
	s.loading = true
	s.Area.SetText(buffer.content, false)
	s.loading = false
	lineStr := logicLineTextAt(buffer.content, buffer.view.cursorLine)
	byteCol := clampLineByteColumn(lineStr, buffer.view.cursorColumn)
	buffer.view.cursorColumn = byteCol
	offset := byteOffsetOfLine(buffer.content, buffer.view.cursorLine+1) + byteCol
	s.Area.Select(offset, offset)
	s.pendingCursor = offset
	s.Area.SetTitle(s.sources.bufferTitle(buffer))
	s.outline.reload(buffer.content, s.sources.annotationsFor(buffer))
	s.reconcileGomacsTabs()
	if s.gomacsMgr != nil && s.buffer != nil {
		s.gomacsMgr.Activate(logicGomacsBufferKey(s.buffer))
	}
	s.syncGomacsFromHost()
}

// stashBuffer stores the edited content and the cursor position of the
// shown buffer back into the buffer, so switching away and back restores
// them.
func (s *LogicEditorScreen) stashBuffer() {
	if s.buffer == nil {
		return
	}
	s.buffer.content = s.Area.GetText()
	row, byteCol := s.areaCursorLineAndByteColumn()
	s.buffer.view.cursorLine = row
	s.buffer.view.cursorColumn = byteCol
	s.buffer.history.record(s.buffer.content, row)
	s.syncGomacsFromHost()
}

// Save writes the buffer through the service write API. An external change
// opens an explicit reload/overwrite/cancel choice instead of overwriting it.
func (s *LogicEditorScreen) Save() {
	if s.buffer == nil {
		return
	}
	s.pullGomacsContentFromBuffer()
	s.stashBuffer()
	version, err := s.persist(nil)
	if err != nil {
		var conflict *storage.ResourceConflict
		if errors.As(err, &conflict) {
			s.confirmExternal(conflict)
			return
		}
		s.app.setError(err)
		return
	}
	s.finishSave(version)
}

func (s *LogicSourcesScreen) SaveAll() {
	if s.editor != nil {
		s.editor.pullAllGomacsContentFromBridges()
	}
	s.stashActive()
	defer s.rememberSession()
	saved := 0
	for _, buffer := range s.buffers.order {
		if !buffer.dirty {
			continue
		}
		var expected *storage.Version
		if buffer.version.Exists {
			version := buffer.version
			expected = &version
		}
		version, err := s.app.Service.SaveLogicSource(buffer.layer, buffer.name, buffer.content, expected)
		if err != nil {
			var conflict *storage.ResourceConflict
			if errors.As(err, &conflict) {
				s.showInEditor(buffer)
				s.editor.version = buffer.version
				s.editor.confirmExternal(conflict)
				return
			}
			s.app.setError(err)
			return
		}
		buffer.version = version
		buffer.savedContent = buffer.content
		buffer.dirty = false
		buffer.externalReload = false
		if s.editor != nil {
			s.editor.syncSavedGomacsBridge(buffer)
		}
		if s.editor != nil && s.editor.buffer == buffer {
			s.editor.version = version
		}
		saved++
	}
	if saved == 0 {
		s.app.Status.SetText(l10n.Tr("tui.logic_no_dirty"))
		return
	}
	s.renderTabs()
	s.app.Status.SetText(l10n.Tr("tui.logic_saved_all", saved))
	s.Reload()
}

func (s *LogicEditorScreen) persist(expected *storage.Version) (storage.Version, error) {
	if expected == nil && s.version.Exists {
		expected = &s.version
	}
	return s.app.Service.SaveLogicSource(s.buffer.layer, s.buffer.name, s.Area.GetText(), expected)
}

func (s *LogicEditorScreen) finishSave(version storage.Version) {
	s.version = version
	s.buffer.version = version
	s.buffer.content = s.Area.GetText()
	s.buffer.savedContent = s.buffer.content
	s.buffer.dirty = false
	s.buffer.externalReload = false
	s.syncGomacsBaselineAndReload()
	s.sources.renderTabs()
	s.app.Status.SetText(l10n.Tr("tui.logic_saved", s.buffer.name))
	s.sources.rememberSession()
	s.sources.Reload()
}

func (s *LogicEditorScreen) confirmExternal(conflict *storage.ResourceConflict) {
	modal := tview.NewModal().SetText(l10n.Tr("tui.logic_external_confirm", s.buffer.name)).
		AddButtons([]string{
			" " + l10n.Tr("tui.logic_reload_external") + " ",
			" " + l10n.Tr("tui.logic_overwrite_external") + " ",
			" " + s.app.iconText(iconCancel, l10n.Tr("tui.cancel")) + " ",
		})
	colors := s.app.ColorTheme
	modal.SetButtonStyle(tcell.StyleDefault.Foreground(colors.ButtonText).Background(colors.ButtonBackground)).
		SetButtonActivatedStyle(tcell.StyleDefault.Foreground(colors.Styles.PrimitiveBackgroundColor).Background(colors.Highlight)).
		SetFocus(2)
	closeModal := func() {
		s.app.Pages.RemovePage("logic-external")
		s.app.Pages.SwitchToPage("logic-editor")
		s.app.Application.SetFocus(s.Area)
	}
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		switch buttonIndex {
		case 0:
			s.reloadExternal(conflict)
			closeModal()
			s.sources.Reload()
		case 1:
			version, err := s.persist(&conflict.External)
			if err != nil {
				s.app.setError(err)
				return
			}
			s.finishSave(version)
			closeModal()
		case 2:
			closeModal()
		}
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			closeModal()
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("logic-external", modal, true)
	s.app.Application.SetFocus(modal)
}

func (s *LogicEditorScreen) reloadExternal(conflict *storage.ResourceConflict) {
	content := string(conflict.Content)
	s.version = conflict.External
	s.buffer.version = conflict.External
	s.buffer.content = content
	s.buffer.savedContent = content
	s.buffer.dirty = false
	s.buffer.externalReload = true
	s.buffer.history.reset(content)
	s.buffer.view.cursorLine, s.buffer.view.cursorColumn = 0, 0
	s.loading = true
	s.Area.SetText(content, false)
	s.loading = false
	s.pendingCursor = 0
	s.syncGomacsBaselineAndReload()
	s.outline.reload(content, s.sources.annotationsFor(s.buffer))
	s.sources.renderTabs()
	s.app.Status.SetText(l10n.Tr("tui.logic_external_reloaded", s.buffer.name))
}

func (s *LogicEditorScreen) Undo() {
	if s.buffer == nil {
		return
	}
	state, ok := s.buffer.history.undo()
	if ok {
		s.applyHistoryState(state)
	}
}

func (s *LogicEditorScreen) Redo() {
	if s.buffer == nil {
		return
	}
	state, ok := s.buffer.history.redo()
	if ok {
		s.applyHistoryState(state)
	}
}

func (s *LogicEditorScreen) applyHistoryState(state logicEditState) {
	s.loading = true
	s.Area.SetText(state.content, false)
	s.loading = false
	offset := byteOffsetOfLine(state.content, state.cursorLine+1)
	s.Area.Select(offset, offset)
	s.pendingCursor = offset
	s.buffer.content = state.content
	s.buffer.view.cursorLine = state.cursorLine
	s.buffer.view.cursorColumn = 0
	s.buffer.dirty = state.content != s.buffer.savedContent
	s.syncGomacsFromHost()
	s.outline.reload(state.content, s.sources.annotationsFor(s.buffer))
	s.sources.renderTabs()
}

// ToggleOutline shows or hides the definitions outline next to the editor.
// Selecting an entry moves the cursor to the definition line.
func (s *LogicEditorScreen) ToggleOutline() {
	if s.outlineOpen {
		s.row.RemoveItem(s.outline.List)
		s.outlineOpen = false
		s.app.Application.SetFocus(s.Area)
		return
	}
	s.row.AddItem(s.outline.List, 32, 0, false)
	s.outlineOpen = true
	s.app.Application.SetFocus(s.outline.List)
}

// jumpToLine places the cursor at the start of the given 1-based line,
// remembers the position in the buffer, and returns the focus to the
// editor. The pending restore keeps the position when the page has not
// been drawn yet: the text area lays out its lines only while drawing.
func (s *LogicEditorScreen) jumpToLine(line int) {
	if line < 1 {
		line = 1
	}
	offset := byteOffsetOfLine(s.Area.GetText(), line)
	s.Area.Select(offset, offset)
	s.pendingCursor = offset
	s.stashBuffer()
	if s.buffer != nil {
		s.buffer.view.cursorLine = line - 1
		s.buffer.view.cursorColumn = 0
		s.syncGomacsFromHost()
	}
	s.app.Application.SetFocus(s.Area)
}

// requestClose closes the editor, asking for confirmation first when the
// buffer carries unsaved edits.
func (s *LogicEditorScreen) requestClose() {
	if s.buffer != nil && s.buffer.dirty {
		s.confirmDiscard()
		return
	}
	s.Close()
}

// confirmDiscard asks whether the unsaved edits of the shown buffer should
// be discarded; keeping the buffer dirty or cancelling leaves the editor
// open.
func (s *LogicEditorScreen) confirmDiscard() {
	modal := tview.NewModal().SetText(l10n.Tr("tui.logic_unsaved_confirm", s.buffer.name)).
		AddButtons([]string{
			" " + s.app.iconText(iconCancel, l10n.Tr("tui.logic_discard")) + " ",
			" " + s.app.iconText(iconCancel, l10n.Tr("tui.cancel")) + " ",
		})
	colors := s.app.ColorTheme
	modal.SetButtonStyle(tcell.StyleDefault.Foreground(colors.ButtonText).Background(colors.ButtonBackground)).
		SetButtonActivatedStyle(tcell.StyleDefault.Foreground(colors.Styles.PrimitiveBackgroundColor).Background(colors.Highlight)).
		SetFocus(1)
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		s.app.Pages.RemovePage("logic-unsaved")
		if buttonIndex == 0 {
			s.sources.buffers.drop(s.buffer)
			s.sources.reconcileGomacsTabs()
			s.buffer = nil
			s.Close()
			return
		}
		s.app.Pages.SwitchToPage("logic-editor")
		s.app.Application.SetFocus(s.Area)
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			s.app.Pages.RemovePage("logic-unsaved")
			s.app.Pages.SwitchToPage("logic-editor")
			s.app.Application.SetFocus(s.Area)
			return nil
		}
		return event
	})
	s.app.Pages.AddAndSwitchToPage("logic-unsaved", modal, true)
	s.app.Application.SetFocus(modal)
}

func (s *LogicEditorScreen) Close() {
	s.stashBuffer()
	if s.buffer != nil && s.app.activeLogicEditor == s {
		s.app.activeLogicEditor = nil
	}
	s.app.Pages.RemovePage("logic-editor")
	s.sources.editor = nil
	s.app.Pages.SwitchToPage("logic")
	s.app.Application.SetFocus(s.sources.List)
}
