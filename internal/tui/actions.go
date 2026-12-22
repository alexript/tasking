package tui

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
)

type ActionID string

const (
	ActionParent       ActionID = "navigation.parent"
	ActionChild        ActionID = "navigation.child"
	ActionExpand       ActionID = "navigation.expand"
	ActionCollapse     ActionID = "navigation.collapse"
	ActionTreeNarrower ActionID = "layout.tree-narrower"
	ActionTreeWider    ActionID = "layout.tree-wider"
	ActionDependency   ActionID = "navigation.dependency"
	ActionBlocked      ActionID = "navigation.blocked"
	ActionQuit         ActionID = "application.quit"
)

type KeyBinding struct {
	Key  tcell.Key
	Rune rune
	Mod  tcell.ModMask
}

type Action struct {
	ID        ActionID
	Label     string
	Icon      string
	Keys      []KeyBinding
	Run       func()
	Available func() bool
}

type ActionRegistry struct {
	mu        sync.RWMutex
	actions   map[ActionID]Action
	byKey     map[KeyBinding]ActionID
	showIcons bool
}

func NewActionRegistry() *ActionRegistry {
	return &ActionRegistry{actions: map[ActionID]Action{}, byKey: map[KeyBinding]ActionID{}}
}

func (r *ActionRegistry) Register(action Action) error {
	if action.Icon == "" {
		action.Icon = iconForAction(action.ID)
	}
	if action.ID == "" || action.Run == nil || len(action.Keys) == 0 {
		return fmt.Errorf("%s", l10n.Tr("error.action_incomplete", action.ID))
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.actions[action.ID]; exists {
		return fmt.Errorf("%s", l10n.Tr("error.action_registered", action.ID))
	}
	for _, key := range action.Keys {
		if previous, exists := r.byKey[key]; exists {
			return fmt.Errorf("%s", l10n.Tr("error.key_bound", key, previous))
		}
	}
	r.actions[action.ID] = action
	for _, key := range action.Keys {
		r.byKey[key] = action.ID
	}
	return nil
}

func (r *ActionRegistry) Handle(event *tcell.EventKey) bool {
	key := KeyBinding{Key: event.Key(), Rune: event.Rune(), Mod: event.Modifiers()}
	r.mu.RLock()
	id, exists := r.byKey[key]
	action := r.actions[id]
	r.mu.RUnlock()
	if !exists {
		return false
	}
	if action.Available == nil || action.Available() {
		action.Run()
		return true
	}
	return false
}

func (r *ActionRegistry) Available(id ActionID) bool {
	r.mu.RLock()
	action, exists := r.actions[id]
	r.mu.RUnlock()
	return exists && (action.Available == nil || action.Available())
}

func (r *ActionRegistry) SetShowIcons(enabled bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.showIcons = enabled
}

func (r *ActionRegistry) Label(id ActionID) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.actions[id].Label
}

func (r *ActionRegistry) SetLabel(id ActionID, label string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	action, exists := r.actions[id]
	if !exists {
		return
	}
	action.Label = label
	r.actions[id] = action
}

func (r *ActionRegistry) Sorted() []Action {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.actions))
	for id := range r.actions {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	result := make([]Action, 0, len(ids))
	for _, id := range ids {
		result = append(result, r.actions[ActionID(id)])
	}
	return result
}

func (r *ActionRegistry) Hints() string {
	r.mu.RLock()
	ids := make([]string, 0, len(r.actions))
	snapshot := make(map[ActionID]Action, len(r.actions))
	for id, action := range r.actions {
		ids = append(ids, string(id))
		snapshot[id] = action
	}
	showIcons := r.showIcons
	r.mu.RUnlock()
	sort.Strings(ids)
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		action := snapshot[ActionID(id)]
		if action.Available != nil && !action.Available() {
			continue
		}
		keys := make([]string, len(action.Keys))
		for index, key := range action.Keys {
			keys[index] = keyBindingName(key)
		}
		label := action.Label
		if showIcons && action.Icon != "" {
			label = action.Icon + " " + label
		}
		parts = append(parts, strings.Join(keys, "/")+" "+label)
	}
	return strings.Join(parts, " · ")
}

func keyBindingName(binding KeyBinding) string {
	name := tcell.KeyNames[binding.Key]
	if binding.Key == tcell.KeyRune {
		name = string(binding.Rune)
	}
	prefix := ""
	if binding.Mod&tcell.ModCtrl != 0 {
		prefix += "Ctrl+"
	}
	if binding.Mod&tcell.ModAlt != 0 {
		prefix += "Alt+"
	}
	if binding.Mod&tcell.ModShift != 0 {
		prefix += "Shift+"
	}
	return prefix + name
}

func runeBinding(key rune) KeyBinding {
	return KeyBinding{Key: tcell.KeyRune, Rune: key}
}
