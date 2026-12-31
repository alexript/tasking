package tui

import (
	"fmt"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
)

// logicBuffer is one open logic source file. The layer and name identify
// the buffer: opening the same file twice reuses the same buffer instead of
// creating a duplicate. The content is the edited text — the on-disk (or
// embedded) content until the user edits it — and view carries the viewer
// scroll position or the editor cursor line so switching back to the buffer
// restores the previous position.
type logicBuffer struct {
	layer          logic.Layer
	name           string
	content        string
	savedContent   string
	dirty          bool
	version        storage.Version
	view           logicBufferView
	history        logicEditHistory
	externalReload bool
}

// logicBufferView is the remembered position of one buffer: the viewer
// scroll row and/or the editor cursor line and byte column within the line,
// depending on which page last showed the buffer.
type logicBufferView struct {
	scrollRow    int
	cursorLine   int
	cursorColumn int
}

type logicEditState struct {
	content    string
	cursorLine int
}

type logicEditHistory struct {
	states []logicEditState
	index  int
}

func (h *logicEditHistory) reset(content string) {
	h.states = []logicEditState{{content: content}}
	h.index = 0
}

func (h *logicEditHistory) record(content string, cursorLine int) {
	if len(h.states) == 0 {
		h.reset(content)
	}
	current := &h.states[h.index]
	if current.content == content {
		current.cursorLine = cursorLine
		return
	}
	h.states = append(h.states[:h.index+1], logicEditState{content: content, cursorLine: cursorLine})
	h.index++
}

func (h *logicEditHistory) undo() (logicEditState, bool) {
	if len(h.states) == 0 || h.index == 0 {
		return logicEditState{}, false
	}
	h.index--
	return h.states[h.index], true
}

func (h *logicEditHistory) redo() (logicEditState, bool) {
	if len(h.states) == 0 || h.index+1 >= len(h.states) {
		return logicEditState{}, false
	}
	h.index++
	return h.states[h.index], true
}

const maxLogicBuffers = 16

func (s *LogicSourcesScreen) openBuffer(file service.LogicSourceFile) *logicBuffer {
	if buffer, ok := s.buffers.byKey[logicBufferKey(file.Layer, file.Name)]; ok {
		return buffer
	}
	if len(s.buffers.order) < maxLogicBuffers {
		return s.buffers.open(file)
	}
	var clean *logicBuffer
	for _, candidate := range s.buffers.order {
		if candidate.dirty {
			continue
		}
		if candidate != s.active {
			clean = candidate
			break
		}
		if clean == nil {
			clean = candidate
		}
	}
	if clean == nil {
		s.app.setError(fmt.Errorf("%s", l10n.Tr("tui.logic_buffer_limit", file.Name, maxLogicBuffers)))
		return nil
	}
	s.buffers.drop(clean)
	s.app.Status.SetText(l10n.Tr("tui.logic_buffer_evicted", maxLogicBuffers, clean.name))
	return s.buffers.open(file)
}

// logicBufferSet is the set of open buffers in the order they were opened.
type logicBufferSet struct {
	order []*logicBuffer
	byKey map[string]*logicBuffer
}

func newLogicBufferSet() *logicBufferSet {
	return &logicBufferSet{byKey: map[string]*logicBuffer{}}
}

// open returns the buffer for the given source file, creating it from the
// file content when it is not open yet.
func (s *logicBufferSet) open(file service.LogicSourceFile) *logicBuffer {
	key := logicBufferKey(file.Layer, file.Name)
	if buffer, ok := s.byKey[key]; ok {
		return buffer
	}
	buffer := &logicBuffer{layer: file.Layer, name: file.Name, content: file.Content, savedContent: file.Content}
	buffer.history.reset(file.Content)
	s.order = append(s.order, buffer)
	s.byKey[key] = buffer
	return buffer
}

// list returns the open buffers in open order.
func (s *logicBufferSet) list() []*logicBuffer {
	return s.order
}

func (s *logicBufferSet) rename(layer logic.Layer, name, newName string) {
	key := logicBufferKey(layer, name)
	buffer, ok := s.byKey[key]
	if !ok {
		return
	}
	delete(s.byKey, key)
	buffer.name = newName
	s.byKey[logicBufferKey(layer, newName)] = buffer
}

// drop removes a buffer from the set: discarding unsaved edits resets the
// buffer, so the next open reads the file from disk again.
func (s *logicBufferSet) drop(buffer *logicBuffer) {
	for index, candidate := range s.order {
		if candidate == buffer {
			s.order = append(s.order[:index], s.order[index+1:]...)
			break
		}
	}
	delete(s.byKey, logicBufferKey(buffer.layer, buffer.name))
}

// next cycles from the given buffer to the following one in open order,
// wrapping around; prev cycles backwards. Both return nil for an empty set.
func (s *logicBufferSet) next(current *logicBuffer) *logicBuffer {
	return s.cycle(current, 1)
}

func (s *logicBufferSet) prev(current *logicBuffer) *logicBuffer {
	return s.cycle(current, -1)
}

func (s *logicBufferSet) cycle(current *logicBuffer, step int) *logicBuffer {
	if len(s.order) == 0 {
		return nil
	}
	index := 0
	for i, buffer := range s.order {
		if buffer == current {
			index = i
			break
		}
	}
	index = (index + step + len(s.order)) % len(s.order)
	return s.order[index]
}

func logicBufferKey(layer logic.Layer, name string) string {
	return fmt.Sprintf("%s/%s", layer, name)
}

// label renders the tab label of one buffer: the layer prefix keeps the
// origin visible when several layers carry the same file name, and the
// asterisk marks unsaved edits.
func (b *logicBuffer) label() string {
	label := logicBufferKey(b.layer, b.name)
	if b.dirty {
		label += "*"
	}
	return label
}
