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
