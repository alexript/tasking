package tui

import (
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
)

func (r *ActionRegistry) Bindings() map[ActionID][]KeyBinding {
	r.mu.RLock()
	defer r.mu.RUnlock()
	bindings := map[ActionID][]KeyBinding{}
	for id, action := range r.actions {
		bindings[id] = append([]KeyBinding(nil), action.Keys...)
	}
	return bindings
}

func (r *ActionRegistry) ApplyBindings(bindings map[ActionID][]KeyBinding) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	byKey := map[KeyBinding]ActionID{}
	updated := make(map[ActionID]Action, len(r.actions))
	for id, action := range r.actions {
		updated[id] = action
	}
	for id, keys := range bindings {
		action, exists := r.actions[id]
		if !exists {
			return fmt.Errorf("%s", l10n.Tr("error.unknown_action", id))
		}
		if len(keys) == 0 {
			return fmt.Errorf("%s", l10n.Tr("error.action_no_keys", id))
		}
		for _, key := range keys {
			if previous, exists := byKey[key]; exists && previous != id {
				return fmt.Errorf("%s", l10n.Tr("error.key_conflict", key, previous, id))
			}
			byKey[key] = id
		}
		action.Keys = append([]KeyBinding(nil), keys...)
		updated[id] = action
	}
	for id, action := range r.actions {
		if _, overridden := bindings[id]; !overridden {
			for _, key := range action.Keys {
				if previous, exists := byKey[key]; exists && previous != id {
					return fmt.Errorf("%s", l10n.Tr("error.key_conflict", key, previous, id))
				}
				byKey[key] = id
			}
		}
	}
	r.actions = updated
	r.byKey = byKey
	return nil
}

func (a *App) applyConfiguredKeys() error {
	bindings := map[ActionID][]KeyBinding{}
	for id, keys := range a.defaultBindings {
		bindings[id] = append([]KeyBinding(nil), keys...)
	}
	value, exists := a.Config.Value("keys")
	if !exists {
		return a.Actions.ApplyBindings(bindings)
	}
	raw, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("%s", l10n.Tr("error.keys_map"))
	}
	for action, configured := range raw {
		keys, err := parseConfiguredKeys(configured)
		if err != nil {
			return fmt.Errorf("keys.%s: %w", action, err)
		}
		bindings[ActionID(action)] = keys
	}
	if err := a.Actions.ApplyBindings(bindings); err != nil {
		return err
	}
	a.Status.SetHints(a.Actions.Hints())
	return nil
}

func parseConfiguredKeys(value any) ([]KeyBinding, error) {
	switch configured := value.(type) {
	case string:
		key, err := parseKeyName(configured)
		if err != nil {
			return nil, err
		}
		return []KeyBinding{key}, nil
	case []any:
		keys := make([]KeyBinding, 0, len(configured))
		for _, item := range configured {
			text, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%s", l10n.Tr("error.key_name_string"))
			}
			key, err := parseKeyName(text)
			if err != nil {
				return nil, err
			}
			keys = append(keys, key)
		}
		return keys, nil
	case []string:
		keys := make([]KeyBinding, 0, len(configured))
		for _, text := range configured {
			key, err := parseKeyName(text)
			if err != nil {
				return nil, err
			}
			keys = append(keys, key)
		}
		return keys, nil
	default:
		return nil, fmt.Errorf("%s", l10n.Tr("error.key_or_list"))
	}
}

func parseKeyName(name string) (KeyBinding, error) {
	name = strings.TrimSpace(name)
	if runes := []rune(name); len(runes) == 1 {
		return runeBinding(runes[0]), nil
	}
	for key, candidate := range tcell.KeyNames {
		if strings.EqualFold(candidate, name) {
			return KeyBinding{Key: key}, nil
		}
	}
	return KeyBinding{}, fmt.Errorf("%s", l10n.Tr("error.unknown_key", name))
}
