package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/rivo/tview"
)

// logicOutline lists the top-level definitions of one logic source for quick
// jumps. The decision recorded for the outline is a static list: it shows
// the definitions in source order with their line numbers and jumps on
// selection, without following the scroll position of the viewer or editor.
type logicOutline struct {
	List        *tview.List
	definitions []logic.Definition
	title       string
	emptyText   string
	jump        func(line int)
}

// newLogicOutline builds the outline for one source content. Selecting an
// entry calls jump with the 1-based line of the definition; an empty label
// shows the emptyText placeholder instead. The jump callback returns the
// focus to the viewer or editor.
func newLogicOutline(app *App, content, title, emptyText string, jump func(line int)) *logicOutline {
	outline := &logicOutline{
		List:      app.newList(),
		title:     title,
		emptyText: emptyText,
		jump:      jump,
	}
	outline.List.SetBorder(true).SetTitle(title)
	outline.List.ShowSecondaryText(false)
	outline.reload(content, nil)
	return outline
}

// reload replaces the listed definitions, keeping the jump callback. The
// outline panel is shared across buffers, so switching the shown buffer
// reloads the list from the new content. The annotations carry the origin
// of every definition: overridden entries name the upper layer that wins
// the name, and added entries mark names new relative to the built-in
// layer.
func (o *logicOutline) reload(content string, annotations map[string]defAnnotation) {
	o.definitions = logic.ScanDefinitions(content)
	o.List.Clear()
	if len(o.definitions) == 0 {
		o.List.AddItem(o.emptyText, "", 0, nil)
		return
	}
	for _, definition := range o.definitions {
		definition := definition
		label := fmt.Sprintf("%s %s (line %d)", definition.Kind, definition.Name, definition.Line)
		if annotation, ok := annotations[definition.Name]; ok {
			if annotation.overridden {
				label += " [" + l10n.Tr("tui.logic_overridden", logicLayerName(annotation.byLayer)) + "]"
			}
			if annotation.added {
				label += " [" + l10n.Tr("tui.logic_added") + "]"
			}
		}
		o.List.AddItem(label, "", 0, nil)
	}
	o.List.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		if index < 0 || index >= len(o.definitions) {
			return
		}
		o.jump(o.definitions[index].Line)
	})
}

// byteOffsetOfLine returns the byte offset of the start of the given 1-based
// line in content, or the length of the content when the line does not
// exist.
func byteOffsetOfLine(content string, line int) int {
	if line <= 1 {
		return 0
	}
	offset := 0
	for current := 1; current < line; current++ {
		index := strings.IndexByte(content[offset:], '\n')
		if index < 0 {
			return len(content)
		}
		offset += index + 1
	}
	return offset
}
