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
			d.Screen.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
		case '\t':
			d.Screen.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
		default:
			d.Screen.InjectKey(tcell.KeyRune, character, tcell.ModNone)
		}
	}
	return d.syncWith(ctx, nil)
}

func (d *UXDriver) injectKeyEvent(ctx context.Context, key tcell.Key, character rune, modifiers tcell.ModMask) error {
	d.Screen.InjectKey(key, character, modifiers)
	return d.syncWith(ctx, nil)
}

func (d *UXDriver) injectClick(ctx context.Context, action ux.ClickAction) error {
	x, y := action.X, action.Y
	if action.ControlID != "" {
		resolvedX, resolvedY, err := d.controlClickPoint(ctx, action.ControlID, action.X, action.Y)
		switch {
		case err == nil:
			x, y = resolvedX, resolvedY
		case x == 0 && y == 0:
			// The recorded control no longer resolves and the step carries
			// no fallback coordinates.
			return err
		default:
			// The control moved, was renamed, or was removed since the
			// recording: the recorded coordinates remain as the fallback
			// target. A zero coordinate pair means "not recorded", since a
			// click on the exact screen origin is not a meaningful target.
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
	d.Screen.InjectMouse(x, y, button, tcell.ModNone)
	return d.syncWith(ctx, nil)
}

func (d *UXDriver) resize(ctx context.Context, action ux.ResizeAction) error {
	d.Screen.SetSize(action.Width, action.Height)
	d.Screen.PostEvent(tcell.NewEventResize(action.Width, action.Height))
	return d.syncWith(ctx, nil)
}

// controlClickPoint resolves the click target for a control-bound click.
// Coarse container controls (role "form", such as search.filters) keep a
// recorded point that lies inside their current bounds and never pre-focus
// the whole form, so the click lands on the intended field and an open
// drop-down list keeps its focus. Fine controls keep center-of-control
// targeting plus SetFocus: an input field's box spans the label and trailing
// space, so the box center can sit outside its narrow text area.
func (d *UXDriver) controlClickPoint(ctx context.Context, controlID string, recordedX, recordedY int) (int, int, error) {
	var x, y, width, height int
	var primitive tview.Primitive
	var snapshot ux.ControlSnapshot
	if err := d.syncWith(ctx, func() {
		for _, control := range d.App.UXControls() {
			if control.ControlID == controlID {
				snapshot = control
				break
			}
		}
		primitive = d.uxControlPrimitive(controlID)
		if primitive != nil {
			if snapshot.Role != "form" {
				d.App.Application.SetFocus(primitive)
			}
			x, y, width, height = primitive.GetRect()
		}
	}); err != nil {
		return 0, 0, err
	}
	if primitive == nil || snapshot.ControlID == "" {
		return 0, 0, fmt.Errorf("unknown UX control %q", controlID)
	}
	if !snapshot.Visible || width <= 0 || height <= 0 {
		return 0, 0, fmt.Errorf("UX control %q is not visible", controlID)
	}
	if !snapshot.Enabled {
		return 0, 0, fmt.Errorf("UX control %q is disabled", controlID)
	}
	if snapshot.Role == "form" && (recordedX != 0 || recordedY != 0) &&
		recordedX >= x && recordedX < x+width && recordedY >= y && recordedY < y+height {
		return recordedX, recordedY, nil
	}
	return x + width/2, y + height/2, nil
}

func (d *UXDriver) uxControlPrimitive(controlID string) tview.Primitive {
	for _, adapter := range d.App.uxControlAdapters() {
		if adapter.id == controlID {
			return adapter.primitive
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
