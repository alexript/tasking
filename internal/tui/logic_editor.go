package tui

import (
	"path/filepath"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// LogicEditorScreen edits one personal-layer logic source. Only the
// personal layer is editable: built-in sources ship inside the binary and
// the project layer is versioned with the repository, so both open in the
// read-only viewer instead. The page is shared: switching buffers loads the
// buffer content into the same text area, keeping every buffer's cursor
// position and dirty state.
type LogicEditorScreen struct {
	app     *App
	sources *LogicSourcesScreen
	Area    *tview.TextArea
	Footer  *tview.TextView
	layout  *tview.Flex
	row     *tview.Flex
	tabs    *tview.TextView
	outline *logicOutline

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
	}
}

// buildEditor creates the shared editor page with its tab bar and outline;
// showInEditor reuses it for every personal-layer buffer.
func (s *LogicSourcesScreen) buildEditor() {
	editor := &LogicEditorScreen{app: s.app, sources: s, pendingCursor: -1}
	editor.Area = tview.NewTextArea()
	editor.Area.SetChangedFunc(func() {
		if editor.loading || editor.buffer == nil {
			return
		}
		editor.buffer.dirty = true
		editor.sources.renderTabs()
	})
	editor.Footer = tview.NewTextView()
	editor.Footer.SetText(l10n.Tr("tui.logic_editor_footer"))
	editor.outline = newLogicOutline("", l10n.Tr("tui.logic_outline_title"), l10n.Tr("tui.logic_no_definitions"), editor.jumpToLine)
	editor.tabs = s.newTabBar()
	column := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(&logicEditorField{TextArea: editor.Area, editor: editor}, 0, 1, true).
		AddItem(editor.Footer, 1, 0, false)
	editor.row = tview.NewFlex().AddItem(column, 0, 1, true)
	editor.layout = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(editor.tabs, 1, 0, false).
		AddItem(editor.row, 0, 1, true)
	editor.layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			if editor.outlineOpen {
				editor.ToggleOutline()
				return nil
			}
			editor.Close()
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
		if event.Key() == tcell.KeyRune {
			switch event.Rune() {
			case 'r':
				s.Reload()
				return nil
			case 'o':
				editor.ToggleOutline()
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
	path := filepath.Join(logic.DefaultPersonalDir(), buffer.name)
	if version, err := storage.FileVersion(path); err == nil {
		s.version = version
	} else {
		s.version = storage.Version{}
	}
	buffer.version = s.version
	s.loading = true
	s.Area.SetText(buffer.content, false)
	s.loading = false
	if buffer.view.cursorLine > 0 {
		s.pendingCursor = byteOffsetOfLine(buffer.content, buffer.view.cursorLine+1)
	} else {
		s.pendingCursor = -1
	}
	s.Area.SetTitle(s.sources.bufferTitle(buffer))
	s.outline.reload(buffer.content)
}

// stashBuffer stores the edited content and the cursor position of the
// shown buffer back into the buffer, so switching away and back restores
// them.
func (s *LogicEditorScreen) stashBuffer() {
	if s.buffer == nil {
		return
	}
	s.buffer.content = s.Area.GetText()
	row, _, _, _ := s.Area.GetCursor()
	s.buffer.view.cursorLine = row
}

// Save writes the buffer through the service write API, keeping the
// expected-version lock across edits so an external change is reported
// instead of overwritten.
func (s *LogicEditorScreen) Save() {
	if s.buffer == nil {
		return
	}
	var expected *storage.Version
	if s.version.Exists {
		expected = &s.version
	}
	version, err := s.app.Service.SaveLogicSource(s.buffer.name, s.Area.GetText(), expected)
	if err != nil {
		s.app.setError(err)
		return
	}
	s.version = version
	s.buffer.version = version
	s.buffer.content = s.Area.GetText()
	s.buffer.dirty = false
	s.sources.renderTabs()
	s.app.Status.SetText(l10n.Tr("tui.logic_saved", s.buffer.name))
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
// editor.
func (s *LogicEditorScreen) jumpToLine(line int) {
	offset := byteOffsetOfLine(s.Area.GetText(), line)
	s.Area.Select(offset, offset)
	s.stashBuffer()
	s.app.Application.SetFocus(s.Area)
}

func (s *LogicEditorScreen) Close() {
	s.stashBuffer()
	s.app.activeLogicEditor = nil
	s.app.Pages.RemovePage("logic-editor")
	s.sources.editor = nil
	s.app.Pages.SwitchToPage("logic")
	s.app.Application.SetFocus(s.sources.List)
}
