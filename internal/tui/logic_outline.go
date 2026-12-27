package tui

import (
	"fmt"
	"strings"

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
}

// newLogicOutline builds the outline for one source content. Selecting an
// entry calls jump with the 1-based line of the definition; an empty label
// shows the emptyText placeholder instead. The jump callback returns the
// focus to the viewer or editor.
func newLogicOutline(content, title, emptyText string, jump func(line int)) *logicOutline {
	outline := &logicOutline{
		List:        tview.NewList(),
		definitions: logic.ScanDefinitions(content),
	}
	outline.List.SetBorder(true).SetTitle(title)
	outline.List.ShowSecondaryText(false)
	if len(outline.definitions) == 0 {
		outline.List.AddItem(emptyText, "", 0, nil)
		return outline
	}
	for _, definition := range outline.definitions {
		definition := definition
		outline.List.AddItem(fmt.Sprintf("%s %s (line %d)", definition.Kind, definition.Name, definition.Line), "", 0, nil)
	}
	outline.List.SetSelectedFunc(func(index int, _, _ string, _ rune) {
		if index < 0 || index >= len(outline.definitions) {
			return
		}
		jump(outline.definitions[index].Line)
	})
	return outline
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
