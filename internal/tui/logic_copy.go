package tui

import (
	"errors"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
)

func logicCopyTarget(source logic.Layer) (logic.Layer, bool) {
	switch source {
	case logic.LayerBuiltin:
		return logic.LayerPersonal, true
	case logic.LayerPersonal:
		return logic.LayerProject, true
	default:
		return source, false
	}
}

func (s *LogicSourcesScreen) finishLogicCopy(target logic.Layer, name string) {
	s.app.Status.SetText(l10n.Tr("tui.logic_copied", name, logicLayerName(target)))
	s.Refresh()
	s.openLogicEditor(target, name)
}

func (s *LogicSourcesScreen) openLogicEditor(layer logic.Layer, name string) {
	for index, entry := range s.entries {
		if !entry.header && entry.file.Layer == layer && entry.file.Name == name {
			s.OpenEditorAt(index)
			return
		}
	}
}

func (s *LogicSourcesScreen) copyViewerSource() {
	if s.active == nil {
		return
	}
	target, ok := logicCopyTarget(s.active.layer)
	if !ok {
		s.app.setError(errors.New(l10n.Tr("tui.logic_no_copy_target", logicLayerName(s.active.layer))))
		return
	}
	if _, err := s.app.Service.CopyLogicSource(s.active.layer, target, s.active.name); err != nil {
		s.app.setError(err)
		return
	}
	s.finishLogicCopy(target, s.active.name)
}

func (s *LogicSourcesScreen) copyViewerDefinition() {
	if s.active == nil {
		return
	}
	definition, ok := s.viewerDefinition()
	if !ok {
		s.app.setError(errors.New(l10n.Tr("tui.logic_copy_definition_required")))
		return
	}
	target, ok := logicCopyTarget(s.active.layer)
	if !ok {
		s.app.setError(errors.New(l10n.Tr("tui.logic_no_copy_target", logicLayerName(s.active.layer))))
		return
	}
	if _, err := s.app.Service.CopyLogicDefinition(s.active.layer, target, definition.Name); err != nil {
		s.app.setError(err)
		return
	}
	s.app.Status.SetText(l10n.Tr("tui.logic_definition_copied", definition.Name, logicLayerName(target)))
	s.Refresh()
	for _, origin := range s.app.Service.LogicDefinitions() {
		if origin.Layer == target && origin.Name == definition.Name {
			s.openLogicEditor(target, origin.File)
		}
	}
}

func (s *LogicSourcesScreen) viewerDefinition() (logic.Definition, bool) {
	if s.active == nil || s.viewer == nil {
		return logic.Definition{}, false
	}
	definitions := logic.ScanDefinitions(s.active.content)
	if len(definitions) == 0 {
		return logic.Definition{}, false
	}
	if s.viewer.outlineOpen {
		index := s.viewer.outline.List.GetCurrentItem()
		if index >= 0 && index < len(definitions) {
			return definitions[index], true
		}
	}
	row, _ := s.viewer.view.GetScrollOffset()
	selected := 0
	for index, definition := range definitions {
		if definition.Line > row+1 {
			break
		}
		selected = index
	}
	return definitions[selected], true
}
