package tui

import (
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/rivo/tview"
)

const (
	iconCancel = "󰜺"
	iconSave   = "󰆓"
	iconApply  = "󰄬"
	iconReset  = "󰑐"
	iconAllow  = "󰄬"
	iconDeny   = "󰜺"
)

var actionIcons = map[ActionID]string{
	ActionParent: "󰁞", ActionChild: "󰁟", ActionExpand: "󰁝", ActionCollapse: "󰁅",
	ActionTreeNarrower: "󰤻", ActionTreeWider: "󰤼", ActionDependency: "󰌹", ActionBlocked: "󰀧",
	ActionQuit: "󰈆", ActionCreate: "󰐕", ActionEdit: "󰏫", ActionMove: "󰁕",
	ActionToggleComplete: "󰄬", ActionDelete: "󰆴", ActionTrash: "󰩺", ActionDependencies: "󰌹",
	ActionSearch: "󰍉", ActionSettings: "󰒓", ActionDiagnostics: "󰃤", ActionHelp: "󰋗",
	ActionDocuments: "󰈔", ActionReady: "󰐱", ActionAgent: "󰚩", ActionProjectAgent: "󰚩", ActionPickWork: "󰐱",
	ActionRegressions: "󰄭", ActionLogic: "󰘧", ActionLogicDelete: "󰆴",
}

var kindIcons = map[domain.Kind]string{
	domain.KindEpic: "󰙅", domain.KindStory: "󰈔", domain.KindTask: "󰄬", domain.KindSubtask: "󰘬", domain.KindBug: "󰃤",
}

var stateIcons = map[domain.State]string{
	domain.StateOpen: "󰀦", domain.StateReady: "󰄬", domain.StateBlocked: "󰀧", domain.StateDone: "󰄬", domain.StateDeleted: "󰆴",
}

func iconForAction(id ActionID) string {
	return actionIcons[id]
}

func (a *App) actionText(id ActionID, text string) string {
	return a.iconText(iconForAction(id), text)
}

func (a *App) iconText(icon, text string) string {
	if a.nerdFontEnabled() && icon != "" {
		return icon + " " + text
	}
	return text
}

func (a *App) symbolTitle(icon, text string) string {
	text = strings.TrimSpace(text)
	if a.nerdFontEnabled() && icon != "" {
		return " " + icon + " " + text + " "
	}
	return " " + text + " "
}

func (a *App) stateSymbol(state domain.State) string {
	if !a.nerdFontEnabled() {
		return ""
	}
	return stateIcons[state]
}

func selectorLabel(label string) string {
	return strings.TrimSpace(label)
}

func applyBorderStyle(nerdFont bool) {
	if nerdFont {
		tview.Borders.TopLeft, tview.Borders.TopRight = '╭', '╮'
		tview.Borders.BottomLeft, tview.Borders.BottomRight = '╰', '╯'
		tview.Borders.TopLeftFocus, tview.Borders.TopRightFocus = '╭', '╮'
		tview.Borders.BottomLeftFocus, tview.Borders.BottomRightFocus = '╰', '╯'
		return
	}
	tview.Borders.TopLeft, tview.Borders.TopRight = tview.BoxDrawingsLightDownAndRight, tview.BoxDrawingsLightDownAndLeft
	tview.Borders.BottomLeft, tview.Borders.BottomRight = tview.BoxDrawingsLightUpAndRight, tview.BoxDrawingsLightUpAndLeft
	tview.Borders.TopLeftFocus, tview.Borders.TopRightFocus = tview.BoxDrawingsDoubleDownAndRight, tview.BoxDrawingsDoubleDownAndLeft
	tview.Borders.BottomLeftFocus, tview.Borders.BottomRightFocus = tview.BoxDrawingsDoubleUpAndRight, tview.BoxDrawingsDoubleUpAndLeft
}
