package tui

import (
	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
)

const (
	ActionLogicOpen           ActionID = "logic.open_entry"
	ActionLogicQuickOpen      ActionID = "logic.quick_open"
	ActionLogicGotoDefinition ActionID = "logic.goto_definition"
	ActionLogicUndo           ActionID = "logic.undo"
	ActionLogicRedo           ActionID = "logic.redo"
	ActionLogicDiffPair       ActionID = "logic.diff_pair"
	ActionLogicDiffFilter     ActionID = "logic.diff_filter"
	ActionLogicDiffChanges    ActionID = "logic.diff_changes"
	ActionLogicFilter         ActionID = "logic.filter"
	ActionLogicSearchDefs     ActionID = "logic.search_definitions"
	ActionLogicFocusList      ActionID = "logic.focus_list"
	ActionLogicOpenFromList   ActionID = "logic.open_from_list"
	ActionLogicOutlineOpen    ActionID = "logic.outline_open"
)

func logicScreenBindings(a *App) []ScreenBinding {
	always := func() bool { return true }
	return []ScreenBinding{
		{ID: ActionLogicClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"logic", "logic-file", "logic-editor", "logic-diff", "logic-diagnostics", "logic-reference", "logic-quick-open", "logic-search"}, Available: always},
		{ID: ActionLogicSave, Label: l10n.Tr("action.logic_save"), Keys: []KeyBinding{{Key: tcell.KeyCtrlS}}, Pages: []string{"logic-editor"}, Available: always},
		{ID: ActionLogicSaveAll, Label: l10n.Tr("action.logic_save_all"), Keys: []KeyBinding{{Key: tcell.KeyCtrlS, Mod: tcell.ModShift}}, Pages: []string{"logic", "logic-file", "logic-editor"}, Available: always},
		{ID: ActionLogicCopy, Label: l10n.Tr("action.logic_copy"), Keys: []KeyBinding{runeBinding('c')}, Pages: []string{"logic-file", "logic-diff"}, Available: always},
		{ID: ActionLogicCopyDefinition, Label: l10n.Tr("action.logic_copy_definition"), Keys: []KeyBinding{runeBinding('C')}, Pages: []string{"logic-file", "logic-diff"}, Available: always},
		{ID: ActionLogicSwitchBuffer, Label: l10n.Tr("action.logic_switch_buffer"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: []string{"logic-file", "logic-editor"}, Available: always},
		{ID: ActionLogicReload, Label: l10n.Tr("action.logic_reload"), Keys: []KeyBinding{runeBinding('r')}, Pages: []string{"logic", "logic-file", "logic-editor", "logic-diagnostics"}, Available: always},
		{ID: ActionLogicOutline, Label: l10n.Tr("action.logic_outline"), Keys: []KeyBinding{runeBinding('o')}, Pages: []string{"logic-file", "logic-editor"}, Available: always},
		{ID: ActionLogicNew, Label: l10n.Tr("action.logic_new"), Keys: []KeyBinding{runeBinding('n')}, Pages: []string{"logic"}, Available: always},
		{ID: ActionLogicRename, Label: l10n.Tr("action.logic_rename"), Keys: []KeyBinding{runeBinding('R')}, Pages: []string{"logic"}, Available: always},
		{ID: ActionLogicDelete, Label: l10n.Tr("action.logic_delete"), Keys: []KeyBinding{runeBinding('D')}, Pages: []string{"logic"}, Available: always},
		{ID: ActionLogicSearch, Label: l10n.Tr("action.logic_search"), Keys: []KeyBinding{runeBinding('/')}, Pages: []string{"logic"}, Available: always},
		{ID: ActionLogicDiagnostics, Label: l10n.Tr("action.logic_diagnostics"), Keys: []KeyBinding{runeBinding('d')}, Pages: []string{"logic"}, Available: always},
		{ID: ActionLogicReference, Label: l10n.Tr("action.logic_reference"), Keys: []KeyBinding{runeBinding('p')}, Pages: []string{"logic", "logic-file", "logic-editor"}, Available: always},
		{ID: ActionLogicBack, Label: l10n.Tr("action.logic_back"), Keys: []KeyBinding{{Key: tcell.KeyLeft, Mod: tcell.ModAlt}}, Pages: []string{"logic-file", "logic-editor", "logic-reference", "logic-diagnostics"}, Available: always},
		{ID: ActionLogicForward, Label: l10n.Tr("action.logic_forward"), Keys: []KeyBinding{{Key: tcell.KeyRight, Mod: tcell.ModAlt}}, Pages: []string{"logic-file", "logic-editor", "logic-reference", "logic-diagnostics"}, Available: always},
		{ID: ActionLogicDiff, Label: l10n.Tr("action.logic_diff"), Keys: []KeyBinding{runeBinding('x')}, Pages: []string{"logic", "logic-file", "logic-editor"}, Available: always},

		{ID: ActionLogicOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"logic", "logic-diagnostics"}, Available: always},
		{ID: ActionLogicQuickOpen, Label: l10n.Tr("tui.logic_quick_open_title"), Keys: []KeyBinding{{Key: tcell.KeyCtrlP}}, Pages: []string{"logic", "logic-file", "logic-editor"}, Available: always},
		{ID: ActionLogicGotoDefinition, Label: l10n.Tr("action.goto_definition"), Keys: []KeyBinding{runeBinding('g')}, Pages: []string{"logic-file", "logic-editor"}, Available: always},
		{ID: ActionLogicUndo, Label: l10n.Tr("action.undo"), Keys: []KeyBinding{{Key: tcell.KeyCtrlZ}}, Pages: []string{"logic-editor"}, Available: always},
		{ID: ActionLogicRedo, Label: l10n.Tr("action.redo"), Keys: []KeyBinding{{Key: tcell.KeyCtrlY}}, Pages: []string{"logic-editor"}, Available: always},
		{ID: ActionLogicDiffPair, Label: l10n.Tr("action.diff_pair"), Keys: []KeyBinding{runeBinding('p')}, Pages: []string{"logic-diff"}, Available: always},
		{ID: ActionLogicDiffFilter, Label: l10n.Tr("action.filter_definitions"), Keys: []KeyBinding{runeBinding('d')}, Pages: []string{"logic-diff"}, Available: always},
		{ID: ActionLogicDiffChanges, Label: l10n.Tr("action.diff_changes"), Keys: []KeyBinding{runeBinding('n'), runeBinding('N')}, Pages: []string{"logic-diff"}, Available: always},
		{ID: ActionLogicFilter, Label: l10n.Tr("action.filter"), Keys: []KeyBinding{runeBinding('f')}, Pages: []string{"logic-diagnostics"}, Available: always},
		{ID: ActionLogicSearchDefs, Label: l10n.Tr("tui.logic_outline_title"), Keys: []KeyBinding{{Key: tcell.KeyCtrlD}}, Pages: []string{"logic-search"}, Available: always},

		{ID: ActionLogicFocusList, Label: l10n.Tr("action.focus_list"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"logic-reference", "logic-quick-open", "logic-search"}, Available: func() bool {
			switch a.mode {
			case "logic-reference":
				return a.activeLogicReference != nil && a.activeLogicReference.Input.HasFocus()
			case "logic-quick-open":
				return a.activeLogicQuickOpen != nil && a.activeLogicQuickOpen.Input.HasFocus()
			case "logic-search":
				return a.activeLogicSearch != nil && a.activeLogicSearch.Input.HasFocus()
			}
			return false
		}},
		{ID: ActionLogicOpenFromList, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"logic-reference", "logic-quick-open", "logic-search"}, Available: func() bool {
			switch a.mode {
			case "logic-reference":
				return a.activeLogicReference != nil && a.activeLogicReference.List.HasFocus()
			case "logic-quick-open":
				return a.activeLogicQuickOpen != nil && a.activeLogicQuickOpen.List.HasFocus()
			case "logic-search":
				return a.activeLogicSearch != nil && a.activeLogicSearch.List.HasFocus()
			}
			return false
		}},
		{ID: ActionLogicOutlineOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"logic-file", "logic-editor"}, Available: func() bool {
			if a.activeLogicSources == nil {
				return false
			}
			switch a.mode {
			case "logic-file":
				return a.activeLogicSources.viewer != nil && a.activeLogicSources.viewer.outline != nil && a.activeLogicSources.viewer.outline.List.HasFocus()
			case "logic-editor":
				return a.activeLogicSources.editor != nil && a.activeLogicSources.editor.outline != nil && a.activeLogicSources.editor.outline.List.HasFocus()
			}
			return false
		}},
	}
}
