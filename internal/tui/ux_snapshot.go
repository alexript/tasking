package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func (d *UXDriver) Snapshot(ctx context.Context) (ux.UXSnapshot, error) {
	var snapshot ux.UXSnapshot
	if err := d.syncWith(ctx, func() {
		snapshot = d.App.captureUXSnapshot(d.Screen)
	}); err != nil {
		return ux.UXSnapshot{}, err
	}
	snapshot = snapshot.Canonical()
	if err := snapshot.Validate(); err != nil {
		return ux.UXSnapshot{}, fmt.Errorf("validate UX snapshot: %w", err)
	}
	return snapshot, nil
}

func (a *App) captureUXSnapshot(screen tcell.SimulationScreen) ux.UXSnapshot {
	cells, width, height := screen.GetContents()
	lines := make([]string, height)
	for y := 0; y < height; y++ {
		var line strings.Builder
		continuation := false
		for x := 0; x < width; x++ {
			if continuation {
				line.WriteRune(' ')
				continuation = false
				continue
			}
			cell := cells[y*width+x]
			if len(cell.Runes) == 0 {
				line.WriteRune(' ')
			} else {
				line.WriteString(string(cell.Runes))
				continuation = tview.TaggedStringWidth(string(cell.Runes)) == 2 && x+1 < width
			}
		}
		lines[y] = line.String()
	}
	page, _ := a.Pages.GetFrontPage()
	if page == "" {
		page = "main"
	}
	controls := a.UXControls()
	focusedID := ""
	for _, control := range controls {
		if control.Visible && control.Focused && (focusedID == "" || control.ControlID < focusedID) {
			focusedID = control.ControlID
		}
	}
	for i := range controls {
		controls[i].Focused = controls[i].ControlID == focusedID
		controls[i].Style = ux.StyleSnapshot{Role: controls[i].Role, Reverse: controls[i].Focused}
	}
	bindings := make([]ux.BindingSnapshot, 0, len(a.Actions.actions))
	for id, action := range a.Actions.actions {
		keys := make([]string, 0, len(action.Keys))
		for _, binding := range action.Keys {
			key := tcell.KeyNames[binding.Key]
			if binding.Key == tcell.KeyRune {
				key = string(binding.Rune)
			}
			keys = append(keys, key)
		}
		enabled := page == "main"
		if id == ActionQuit {
			enabled = a.quitBindingActive()
		}
		bindings = append(bindings, ux.BindingSnapshot{ID: string(id), Key: strings.Join(keys, "/"), Description: action.Label, Enabled: enabled})
	}
	if a.activeForm != nil {
		bindings = append(bindings,
			ux.BindingSnapshot{ID: "form.next", Key: "Tab", Description: a.Actions.actions[ActionEdit].Label, Enabled: true},
			ux.BindingSnapshot{ID: "form.previous", Key: "Backtab", Description: a.Actions.actions[ActionParent].Label, Enabled: true},
			ux.BindingSnapshot{ID: "editing.backspace", Key: "Backspace", Description: a.Actions.actions[ActionEdit].Label, Enabled: true},
		)
	}
	cursorX, cursorY, cursorVisible := screen.GetCursor()
	statusLevel := "info"
	statusText := a.Status.GetText(false)
	if strings.HasPrefix(statusText, "Error:") {
		statusLevel = "error"
	}
	return ux.UXSnapshot{
		Page: page, Width: width, Height: height, Text: strings.Join(lines, "\n"),
		Controls: controls, FocusControlID: focusedID,
		Status: ux.StatusSnapshot{Text: statusText, Level: statusLevel}, Bindings: bindings,
		Cursor: ux.CursorSnapshot{X: cursorX, Y: cursorY, Visible: cursorVisible},
		State: ux.AppStateSnapshot{
			Mode: page, SelectedEntityID: string(a.selected), EntityCount: len(a.Service.Entities()),
			Dirty: a.activeForm != nil, Busy: a.spinnerOps > 0,
		},
	}
}
