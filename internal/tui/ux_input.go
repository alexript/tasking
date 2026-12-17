package tui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func (d *UXDriver) injectKey(ctx context.Context, action ux.KeyAction) error {
	key, character, modifiers, err := parseUXKey(action)
	if err != nil {
		return err
	}
	return d.injectKeyEvent(ctx, key, character, modifiers)
}

func (d *UXDriver) injectText(ctx context.Context, text string) error {
	for _, character := range text {
		switch character {
		case '\n':
			if err := d.injectKeyEvent(ctx, tcell.KeyEnter, 0, tcell.ModNone); err != nil {
				return err
			}
		case '\t':
			if err := d.injectKeyEvent(ctx, tcell.KeyTab, 0, tcell.ModNone); err != nil {
				return err
			}
		default:
			if err := d.injectKeyEvent(ctx, tcell.KeyRune, character, tcell.ModNone); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d *UXDriver) injectKeyEvent(ctx context.Context, key tcell.Key, character rune, modifiers tcell.ModMask) error {
	previous := d.keys.Value()
	d.Screen.InjectKey(key, character, modifiers)
	if err := d.keys.WaitNext(ctx, previous); err != nil {
		return err
	}
	return d.barrier()
}

func (d *UXDriver) injectClick(ctx context.Context, action ux.ClickAction) error {
	x, y := action.X, action.Y
	if action.ControlID != "" {
		var err error
		x, y, err = d.controlCenter(action.ControlID)
		if err != nil {
			return err
		}
	}
	width, height := d.Screen.Size()
	if x < 0 || y < 0 || x >= width || y >= height {
		return fmt.Errorf("click coordinates (%d,%d) are outside %dx%d screen", x, y, width, height)
	}
	button, err := parseUXMouseButton(action.Button)
	if err != nil {
		return err
	}
	if err := d.injectMouse(ctx, x, y, button); err != nil {
		return err
	}
	return d.injectMouse(ctx, x, y, tcell.ButtonNone)
}

func (d *UXDriver) injectMouse(ctx context.Context, x, y int, button tcell.ButtonMask) error {
	previous := d.mice.Value()
	d.Screen.InjectMouse(x, y, button, tcell.ModNone)
	if err := d.mice.WaitNext(ctx, previous); err != nil {
		return err
	}
	return d.barrier()
}

func (d *UXDriver) resize(ctx context.Context, action ux.ResizeAction) error {
	previous := d.keys.Value()
	d.Screen.SetSize(action.Width, action.Height)
	d.Screen.PostEvent(tcell.NewEventResize(action.Width, action.Height))
	d.Screen.InjectKey(tcell.KeyRune, uxSynchronizationRune, uxSynchronizationModifiers)
	if err := d.keys.WaitNext(ctx, previous); err != nil {
		return err
	}
	return d.barrier()
}

func (d *UXDriver) controlCenter(controlID string) (int, int, error) {
	var x, y, width, height int
	var primitive tview.Primitive
	d.App.Application.QueueUpdateDraw(func() {
		primitive = d.uxControlPrimitive(controlID)
		if primitive != nil {
			x, y, width, height = primitive.GetRect()
		}
	})
	if primitive == nil {
		return 0, 0, fmt.Errorf("unknown UX control %q", controlID)
	}
	if width <= 0 || height <= 0 {
		return 0, 0, fmt.Errorf("UX control %q is not visible", controlID)
	}
	return x + width/2, y + height/2, nil
}

func (d *UXDriver) uxControlPrimitive(controlID string) tview.Primitive {
	app := d.App
	switch controlID {
	case "main.entities":
		return app.Tree
	case "main.details":
		return app.Details
	case "main.dependencies":
		return app.Dependencies
	}
	if form := app.activeForm; form != nil {
		switch controlID {
		case "entity-form.kind":
			return form.kind
		case "entity-form.title":
			return form.title
		case "entity-form.description":
			return form.description
		case "entity-form.priority":
			return form.priority
		case "entity-form.parent":
			return form.parent
		case "entity-form.save":
			return form.Form.GetButton(0)
		case "entity-form.cancel":
			return form.Form.GetButton(1)
		}
	}
	if search := app.activeSearch; search != nil {
		switch controlID {
		case "search.query":
			return search.Query
		case "search.filters":
			return search.Controls
		case "search.results":
			return search.Results
		case "search.preview":
			return search.Preview
		}
	}
	if settings := app.activeSettings; settings != nil {
		switch controlID {
		case "settings.scope":
			return settings.Scope
		case "settings.theme":
			return settings.Theme
		case "settings.nerdfont":
			return settings.NerdFont
		case "settings.scrollbars":
			return settings.Scrollbars
		case "settings.search.sort":
			return settings.SearchSort
		case "settings.search.group":
			return settings.SearchGroup
		case "settings.search.limit":
			return settings.SearchLimit
		case "settings.agents":
			return settings.Agents
		case "settings.keys":
			return settings.Keys
		case "settings.reset-key":
			return settings.ResetKey
		case "settings.save":
			return settings.Form.GetButton(0)
		case "settings.apply-session":
			return settings.Form.GetButton(1)
		case "settings.reset":
			return settings.Form.GetButton(2)
		case "settings.cancel":
			return settings.Form.GetButton(3)
		}
	}
	return nil
}

func parseUXKey(action ux.KeyAction) (tcell.Key, rune, tcell.ModMask, error) {
	name := strings.TrimSpace(action.Key)
	modifierNames := append([]string(nil), action.Modifiers...)
	if name != "+" && strings.Contains(name, "+") {
		parts := strings.Split(name, "+")
		name = parts[len(parts)-1]
		modifierNames = append(modifierNames, parts[:len(parts)-1]...)
	}
	modifiers := tcell.ModNone
	for _, modifierName := range modifierNames {
		switch strings.ToLower(strings.TrimSpace(modifierName)) {
		case "shift":
			modifiers |= tcell.ModShift
		case "ctrl", "control":
			modifiers |= tcell.ModCtrl
		case "alt":
			modifiers |= tcell.ModAlt
		case "meta":
			modifiers |= tcell.ModMeta
		case "hyper":
			modifiers |= tcell.ModHyper
		default:
			return 0, 0, 0, fmt.Errorf("unknown key modifier %q", modifierName)
		}
	}
	if utf8.RuneCountInString(name) == 1 {
		character, _ := utf8.DecodeRuneInString(name)
		return tcell.KeyRune, character, modifiers, nil
	}
	switch strings.ToLower(name) {
	case "esc", "escape":
		return tcell.KeyEscape, 0, modifiers, nil
	case "return":
		return tcell.KeyEnter, 0, modifiers, nil
	case "space":
		return tcell.KeyRune, ' ', modifiers, nil
	case "ins":
		return tcell.KeyInsert, 0, modifiers, nil
	case "del":
		return tcell.KeyDelete, 0, modifiers, nil
	}
	type namedKey struct {
		code tcell.Key
		name string
	}
	names := make([]namedKey, 0, len(tcell.KeyNames))
	for code, keyName := range tcell.KeyNames {
		names = append(names, namedKey{code: code, name: keyName})
	}
	sort.Slice(names, func(i, j int) bool {
		if names[i].name == names[j].name {
			return names[i].code < names[j].code
		}
		return names[i].name < names[j].name
	})
	for _, named := range names {
		if named.code != tcell.KeyRune && strings.EqualFold(name, named.name) {
			return named.code, 0, modifiers, nil
		}
	}
	return 0, 0, 0, fmt.Errorf("unknown key %q", action.Key)
}

func parseUXMouseButton(button string) (tcell.ButtonMask, error) {
	switch strings.ToLower(strings.TrimSpace(button)) {
	case "", "left", "primary":
		return tcell.ButtonPrimary, nil
	case "right", "secondary":
		return tcell.ButtonSecondary, nil
	case "middle":
		return tcell.ButtonMiddle, nil
	default:
		return tcell.ButtonNone, fmt.Errorf("unknown mouse button %q", button)
	}
}
