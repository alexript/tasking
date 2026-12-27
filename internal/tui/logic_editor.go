package tui

import (
	"path/filepath"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// LogicEditorScreen edits one personal-layer logic source. Only the
// personal layer is editable: built-in sources ship inside the binary and
// the project layer is versioned with the repository, so both open in the
// read-only viewer instead.
type LogicEditorScreen struct {
	app     *App
	sources *LogicSourcesScreen
	file    service.LogicSourceFile
	Area    *tview.TextArea
	Footer  *tview.TextView
	version storage.Version
}

// OpenEditorAt opens the personal-layer source file at the given list
// index in the editor. Non-personal entries stay in the read-only viewer.
func (s *LogicSourcesScreen) OpenEditorAt(index int) *LogicEditorScreen {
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
	if file.Layer != logic.LayerPersonal {
		return nil
	}
	path := filepath.Join(logic.DefaultPersonalDir(), file.Name)
	version, err := storage.FileVersion(path)
	if err != nil {
		s.app.setError(err)
		return nil
	}
	screen := &LogicEditorScreen{
		app: s.app, sources: s, file: file,
		Area: tview.NewTextArea(), Footer: tview.NewTextView(), version: version,
	}
	title := l10n.Tr("tui.logic_source_title", logicLayerName(file.Layer), tview.Escape(file.Name))
	screen.Area.SetBorder(true).SetTitle(s.app.symbolTitle(iconForAction(ActionLogic), title))
	screen.Area.SetText(file.Content, false)
	screen.Footer.SetText(l10n.Tr("tui.logic_editor_footer"))
	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(screen.Area, 0, 1, true).
		AddItem(screen.Footer, 1, 0, false)
	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			screen.Close()
			return nil
		}
		if event.Key() == tcell.KeyCtrlS {
			screen.Save()
			return nil
		}
		if event.Key() == tcell.KeyRune && event.Rune() == 'r' {
			screen.sources.Reload()
			return nil
		}
		return event
	})
	s.app.activeLogicEditor = screen
	s.app.Pages.AddAndSwitchToPage("logic-editor", layout, true)
	s.app.Application.SetFocus(screen.Area)
	return screen
}

// Save writes the buffer through the service write API, keeping the
// expected-version lock across edits so an external change is reported
// instead of overwritten.
func (s *LogicEditorScreen) Save() {
	var expected *storage.Version
	if s.version.Exists {
		expected = &s.version
	}
	version, err := s.app.Service.SaveLogicSource(s.file.Name, s.Area.GetText(), expected)
	if err != nil {
		s.app.setError(err)
		return
	}
	s.version = version
	s.app.Status.SetText(l10n.Tr("tui.logic_saved", s.file.Name))
}

func (s *LogicEditorScreen) Close() {
	s.app.activeLogicEditor = nil
	s.app.Pages.RemovePage("logic-editor")
	s.app.Pages.SwitchToPage("logic")
	s.app.Application.SetFocus(s.sources.List)
}
