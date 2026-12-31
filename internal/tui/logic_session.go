package tui

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
)

func (s *LogicSourcesScreen) rememberSession() {
	buffers := make([]state.LogicBufferState, 0, len(s.buffers.order))
	active := ""
	for _, buffer := range s.buffers.order {
		item := state.LogicBufferState{
			Layer: buffer.layer.String(), Name: buffer.name,
			Content: buffer.content, SavedContent: buffer.savedContent, Dirty: buffer.dirty,
			ScrollRow: buffer.view.scrollRow, CursorLine: buffer.view.cursorLine, CursorColumn: buffer.view.cursorColumn,
		}
		if buffer == s.active {
			active = logicBufferKey(buffer.layer, buffer.name)
			if s.viewer != nil && s.app.activeLogicFile != nil {
				item.ScrollRow, _ = s.viewer.view.GetScrollOffset()
			}
			if s.editor != nil && s.app.activeLogicEditor != nil {
				row, byteCol := s.editor.areaCursorLineAndByteColumn()
				item.CursorLine, item.CursorColumn = row, byteCol
				buffer.view.cursorLine, buffer.view.cursorColumn = row, byteCol
			}
		}
		buffers = append(buffers, item)
	}
	app := s.app
	app.sessionMu.Lock()
	app.Session.LogicBuffers = buffers
	app.Session.ActiveLogicBuffer = active
	app.rememberSelectionLocked()
	app.sessionMu.Unlock()
}

func (s *LogicSourcesScreen) restoreSession() {
	sessionState := s.app.sessionSnapshot()
	active := sessionState.ActiveLogicBuffer
	for _, saved := range sessionState.LogicBuffers {
		layer, ok := logicLayerFromState(saved.Layer)
		if !ok {
			continue
		}
		for _, entry := range s.entries {
			if entry.header || entry.file.Layer != layer || entry.file.Name != saved.Name {
				continue
			}
			buffer := s.openBuffer(entry.file)
			if buffer == nil {
				break
			}
			if saved.Dirty {
				buffer.content = saved.Content
				buffer.savedContent = saved.SavedContent
				buffer.dirty = true
				buffer.externalReload = entry.file.Content != saved.SavedContent
				buffer.version = logicContentVersion(saved.SavedContent)
			} else {
				buffer.content = entry.file.Content
				buffer.savedContent = entry.file.Content
				if layer != logic.LayerBuiltin {
					buffer.version, _ = storage.FileVersion(s.logicSourcePath(layer, saved.Name))
				}
			}
			buffer.view.scrollRow = saved.ScrollRow
			buffer.view.cursorLine = saved.CursorLine
			buffer.view.cursorColumn = saved.CursorColumn
			buffer.history.reset(buffer.content)
			break
		}
	}
	for _, buffer := range s.buffers.order {
		if logicBufferKey(buffer.layer, buffer.name) != active {
			continue
		}
		if buffer.layer == logic.LayerBuiltin {
			s.showInViewer(buffer)
		} else {
			s.showInEditor(buffer)
		}
		return
	}
}

func logicLayerFromState(value string) (logic.Layer, bool) {
	switch value {
	case "builtin":
		return logic.LayerBuiltin, true
	case "personal":
		return logic.LayerPersonal, true
	case "project":
		return logic.LayerProject, true
	default:
		return logic.Layer(0), false
	}
}

func logicContentVersion(content string) storage.Version {
	digest := sha256.Sum256([]byte(content))
	return storage.Version{Digest: hex.EncodeToString(digest[:]), Exists: true}
}
