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

// ScreenBinding describes keys owned by a screen. Pages optionally restricts
// the binding by front page (a trailing * matches a page prefix); Available
// can additionally inspect screen state and focus without taking locks held
// by tview draw. The owning screen handles keys through its input capture.
type ScreenBinding struct {
	ID        ActionID
	Label     string
	Keys      []KeyBinding
	Pages     []string
	Available func() bool
}

type ActionRegistry struct {
	mu         sync.RWMutex
	actions    map[ActionID]Action
	byKey      map[KeyBinding]ActionID
	screens    []ScreenBinding
	showIcons  bool
	generation uint64
	hints      map[string]cachedHints
}

// cachedHints memoizes the composed hint string of one front page together
// with the availability outcomes it was built from: the string is reused only
// while the registry content, the icon mode and every Available() verdict are
// unchanged.
type cachedHints struct {
	generation uint64
	showIcons  bool
	available  []bool
	text       string
}

func NewActionRegistry() *ActionRegistry {
	return &ActionRegistry{actions: map[ActionID]Action{}, byKey: map[KeyBinding]ActionID{}, hints: map[string]cachedHints{}}
}

// invalidateHints drops the per-page hint cache after any registry mutation.
func (r *ActionRegistry) invalidateHints() {
	r.generation++
	r.hints = map[string]cachedHints{}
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
	r.invalidateHints()
	return nil
}

// RegisterScreenBindings records the contextual bindings of overlay screens.
// They are never routed through Handle: the owning screens keep consuming the
// keys, the registry only reports them while the screen page is front.
func (r *ActionRegistry) RegisterScreenBindings(bindings []ScreenBinding) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	known := make(map[ActionID]bool, len(r.actions)+len(r.screens)+len(bindings))
	for id := range r.actions {
		known[id] = true
	}
	for _, existing := range r.screens {
		known[existing.ID] = true
	}
	for _, binding := range bindings {
		if binding.ID == "" || binding.Label == "" || len(binding.Keys) == 0 || binding.Available == nil {
			return fmt.Errorf("%s", l10n.Tr("error.action_incomplete", binding.ID))
		}
		if known[binding.ID] {
			return fmt.Errorf("%s", l10n.Tr("error.action_registered", binding.ID))
		}
		known[binding.ID] = true
		r.screens = append(r.screens, binding)
	}
	r.invalidateHints()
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

// ScreenKeyActive reports whether a ScreenBinding carrying the given key is
// active on page right now. Available callbacks run outside the registry lock
// and must only read widget state without taking tview draw locks.
func (r *ActionRegistry) ScreenKeyActive(page string, key KeyBinding) bool {
	r.mu.RLock()
	var candidates []ScreenBinding
	for _, binding := range r.screens {
		if len(binding.Pages) > 0 && !bindingMatchesPage(binding, page) {
			continue
		}
		if transientModePages[page] && len(binding.Pages) == 0 {
			continue
		}
		for _, bindingKey := range binding.Keys {
			if bindingKey == key {
				candidates = append(candidates, binding)
				break
			}
		}
	}
	r.mu.RUnlock()
	for _, binding := range candidates {
		if binding.Available == nil || binding.Available() {
			return true
		}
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
	if r.showIcons == enabled {
		return
	}
	r.showIcons = enabled
	r.invalidateHints()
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
	r.invalidateHints()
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

// Hints returns bindings available on the main page.
func (r *ActionRegistry) Hints() string {
	return r.HintsFor("main")
}

// HintsFor returns only actions and screen bindings relevant to the given
// front page. Legacy bindings without explicit Pages are hidden on transient
// overlays so they cannot leak from the underlying screen. The composed string
// is cached per page and reused while the registry, the icon mode and the
// availability verdicts stay unchanged.
func (r *ActionRegistry) HintsFor(page string) string {
	r.mu.RLock()
	generation := r.generation
	showIcons := r.showIcons
	ids := make([]string, 0, len(r.actions))
	snapshot := make(map[ActionID]Action, len(r.actions))
	for id, action := range r.actions {
		ids = append(ids, string(id))
		snapshot[id] = action
	}
	screens := make([]ScreenBinding, len(r.screens))
	copy(screens, r.screens)
	cached, hasCached := r.hints[page]
	r.mu.RUnlock()
	sort.Strings(ids)

	available := make([]bool, 0, len(ids)+len(screens))
	for _, id := range ids {
		if page != "main" {
			break
		}
		action := snapshot[ActionID(id)]
		available = append(available, action.Available == nil || action.Available())
	}
	for _, binding := range screens {
		if len(binding.Pages) > 0 && !bindingMatchesPage(binding, page) {
			continue
		}
		if transientModePages[page] && len(binding.Pages) == 0 {
			continue
		}
		available = append(available, binding.Available())
	}
	if hasCached && cached.generation == generation && cached.showIcons == showIcons && equalAvailability(cached.available, available) {
		return cached.text
	}

	parts := make([]string, 0, len(ids)+len(screens))
	mark := 0
	for _, id := range ids {
		if page != "main" {
			break
		}
		action := snapshot[ActionID(id)]
		usable := available[mark]
		mark++
		if !usable {
			continue
		}
		parts = append(parts, bindingHint(action.Keys, action.Label, action.Icon, showIcons))
	}
	for _, binding := range screens {
		if len(binding.Pages) > 0 && !bindingMatchesPage(binding, page) {
			continue
		}
		if transientModePages[page] && len(binding.Pages) == 0 {
			continue
		}
		usable := available[mark]
		mark++
		if !usable {
			continue
		}
		parts = append(parts, bindingHint(binding.Keys, binding.Label, "", false))
	}
	text := strings.Join(parts, " · ")
	r.mu.Lock()
	if r.generation == generation {
		r.hints[page] = cachedHints{generation: generation, showIcons: showIcons, available: available, text: text}
	}
	r.mu.Unlock()
	return text
}

func equalAvailability(left, right []bool) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func bindingMatchesPage(binding ScreenBinding, page string) bool {
	for _, candidate := range binding.Pages {
		if candidate == page {
			return true
		}
		if strings.HasSuffix(candidate, "*") && strings.HasPrefix(page, strings.TrimSuffix(candidate, "*")) {
			return true
		}
	}
	return false
}

func bindingHint(keys []KeyBinding, label, icon string, showIcons bool) string {
	names := make([]string, len(keys))
	for index, key := range keys {
		names[index] = keyBindingName(key)
	}
	if showIcons && icon != "" {
		label = icon + " " + label
	}
	return strings.Join(names, "/") + " " + label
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
