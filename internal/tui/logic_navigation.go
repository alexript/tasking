package tui

import "github.com/alexript/tasking/internal/logic"

const defaultLogicNavigationLimit = 32

type logicNavigationLocation struct {
	page   string
	layer  logic.Layer
	file   string
	line   int
	detail string
}

type logicNavigationHistory struct {
	locations []logicNavigationLocation
	current   int
	limit     int
}

func newLogicNavigationHistory(limit int) logicNavigationHistory {
	if limit <= 0 {
		limit = defaultLogicNavigationLimit
	}
	return logicNavigationHistory{current: -1, limit: limit}
}

func (h *logicNavigationHistory) record(location logicNavigationLocation) bool {
	if h.current >= 0 && h.locations[h.current] == location {
		return false
	}
	if h.current >= 0 {
		h.locations = h.locations[:h.current+1]
	} else {
		h.locations = nil
	}
	h.locations = append(h.locations, location)
	if len(h.locations) > h.limit {
		drop := len(h.locations) - h.limit
		copy(h.locations, h.locations[drop:])
		h.locations = h.locations[:h.limit]
	}
	h.current = len(h.locations) - 1
	return true
}

func (h *logicNavigationHistory) visit(location logicNavigationLocation) bool {
	if h.current >= 0 {
		current := h.locations[h.current]
		if current.page == location.page && current.layer == location.layer && current.file == location.file {
			if current == location {
				return false
			}
			h.locations[h.current] = location
			return true
		}
	}
	return h.record(location)
}

func (h *logicNavigationHistory) back() (logicNavigationLocation, bool) {
	if h.current <= 0 {
		return logicNavigationLocation{}, false
	}
	h.current--
	return h.locations[h.current], true
}

func (h *logicNavigationHistory) forward() (logicNavigationLocation, bool) {
	if h.current < 0 || h.current >= len(h.locations)-1 {
		return logicNavigationLocation{}, false
	}
	h.current++
	return h.locations[h.current], true
}

func (s *LogicSourcesScreen) recordCurrentNavigation() {
	location := logicNavigationLocation{page: s.app.mode}
	switch s.app.mode {
	case "logic-file":
		if s.active == nil || s.viewer == nil {
			return
		}
		location.layer = s.active.layer
		location.file = s.active.name
		row, _ := s.viewer.view.GetScrollOffset()
		location.line = row + 1
	case "logic-editor":
		if s.active == nil || s.editor == nil {
			return
		}
		location.layer = s.active.layer
		location.file = s.active.name
		row, _, _, _ := s.editor.Area.GetCursor()
		location.line = row + 1
	case "logic-reference":
		if s.app.activeLogicReference == nil {
			return
		}
		location.detail = s.app.activeLogicReference.Input.GetText()
	case "logic-diagnostics":
		screen := s.app.activeLogicDiagnostics
		if screen == nil {
			return
		}
		if screen.layer >= 0 {
			location.detail = screen.layer.String()
		}
	default:
		return
	}
	s.navigation.visit(location)
}

func (s *LogicSourcesScreen) navigateBack() {
	s.recordCurrentNavigation()
	location, ok := s.navigation.back()
	if !ok {
		return
	}
	s.restoreNavigation(location)
}

func (s *LogicSourcesScreen) navigateForward() {
	s.recordCurrentNavigation()
	location, ok := s.navigation.forward()
	if !ok {
		return
	}
	s.restoreNavigation(location)
}

func (s *LogicSourcesScreen) restoreNavigation(location logicNavigationLocation) {
	if s.app.activeLogicReference != nil {
		s.app.activeLogicReference.Close()
	}
	if s.app.activeLogicDiagnostics != nil {
		s.app.activeLogicDiagnostics.Close()
	}
	switch location.page {
	case "logic-file", "logic-editor":
		if err := s.openLogicLocationMode(location.layer, location.file, location.line, location.page == "logic-editor"); err != nil {
			s.app.setError(err)
			return
		}
		s.navigation.visit(location)
	case "logic-reference":
		s.app.showLogicReference(location.detail)
	case "logic-diagnostics":
		layer := logic.Layer(-1)
		for candidate := logic.LayerBuiltin; candidate <= logic.LayerProject; candidate++ {
			if candidate.String() == location.detail {
				layer = candidate
				break
			}
		}
		s.app.showLogicDiagnostics(layer)
	}
}
