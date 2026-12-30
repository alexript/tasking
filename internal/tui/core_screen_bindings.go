package tui

import (
	"sort"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
)

const (
	ActionFormSwitchFocus ActionID = "form.switch_focus"
	ActionFormActivate    ActionID = "form.activate"
	ActionFormCancel      ActionID = "form.cancel"

	ActionModalSwitchFocus ActionID = "modal.switch_focus"
	ActionModalSelect      ActionID = "modal.select"
	ActionModalCancel      ActionID = "modal.cancel"

	ActionReadySwitchFocus ActionID = "ready.switch_focus"
	ActionReadyOpen        ActionID = "ready.open"
	ActionReadyClose       ActionID = "ready.close"

	ActionDependenciesSwitchTab     ActionID = "dependencies.tab"
	ActionDependenciesSwitchBacktab ActionID = "dependencies.backtab"
	ActionDependenciesAdd           ActionID = "dependencies.add"
	ActionDependenciesRemove        ActionID = "dependencies.remove"
	ActionDependenciesActivate      ActionID = "dependencies.activate"
	ActionDependenciesClose         ActionID = "dependencies.close"
	ActionSearchSwitchFocus         ActionID = "search.switch_focus"
	ActionSearchOpen                ActionID = "search.open_result"
	ActionSearchClose               ActionID = "search.close_result"
	ActionDiagnosticsReload         ActionID = "diagnostics.reload"
	ActionDiagnosticsClose          ActionID = "diagnostics.close"
	ActionTrashRestore              ActionID = "trash.restore"
	ActionTrashClose                ActionID = "trash.close"
	ActionSettingsSwitchFocus       ActionID = "settings.switch_focus"
	ActionSettingsActivate          ActionID = "settings.activate"
	ActionSettingsClose             ActionID = "settings.close"
	ActionAgentSelectionOpen        ActionID = "agent_selection.open"
	ActionAgentSelectionClose       ActionID = "agent_selection.close"
	ActionBlockedWorkScroll         ActionID = "blocked_work.scroll"
	ActionBlockedWorkClose          ActionID = "blocked_work.close"
	ActionAgentSend                 ActionID = "agent.send"
	ActionAgentCancelRun            ActionID = "agent.cancel_run"
	ActionAgentReconnect            ActionID = "agent.reconnect"
	ActionAgentClose                ActionID = "agent.close"
	ActionHelpClose                 ActionID = "help.close"
)

func formHintPages() []string {
	return []string{
		"agent-editor", "entity-form", "epic-group-form", "group-form",
		"logic-create", "logic-goto", "logic-rename", "regression-case-form",
	}
}

func transientPageNames() []string {
	pages := make([]string, 0, len(transientModePages))
	for page := range transientModePages {
		pages = append(pages, page)
	}
	sort.Strings(pages)
	return pages
}

func coreScreenBindings(a *App) []ScreenBinding {
	always := func() bool { return true }
	readyTableFocused := func() bool {
		return a.activeReady != nil && a.activeReady.Table.HasFocus()
	}
	return []ScreenBinding{
		{ID: ActionFormSwitchFocus, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: formHintPages(), Available: always},
		{ID: ActionFormActivate, Label: l10n.Tr("action.activate"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: formHintPages(), Available: always},
		{ID: ActionFormCancel, Label: l10n.Tr("action.cancel"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: formHintPages(), Available: always},

		{ID: ActionModalSwitchFocus, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: transientPageNames(), Available: always},
		{ID: ActionModalSelect, Label: l10n.Tr("action.select"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: transientPageNames(), Available: always},
		{ID: ActionModalCancel, Label: l10n.Tr("action.cancel"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: transientPageNames(), Available: always},

		{ID: ActionReadySwitchFocus, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: []string{"ready"}, Available: always},
		{ID: ActionReadyOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"ready"}, Available: readyTableFocused},
		{ID: ActionReadyClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"ready"}, Available: always},

		{ID: ActionDependenciesSwitchTab, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}}, Pages: []string{"dependencies"}, Available: always},
		{ID: ActionDependenciesSwitchBacktab, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyBacktab}}, Pages: []string{"dependencies"}, Available: func() bool {
			return a.activeDependencies != nil && !a.activeDependencies.Search.HasFocus()
		}},
		{ID: ActionDependenciesActivate, Label: l10n.Tr("action.select"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"dependencies"}, Available: always},
		{ID: ActionDependenciesAdd, Label: l10n.Tr("action.add"), Keys: []KeyBinding{runeBinding('a')}, Pages: []string{"dependencies"}, Available: func() bool {
			return a.activeDependencies != nil && a.activeDependencies.Candidates.HasFocus() && a.activeDependencies.Candidates.GetItemCount() > 0
		}},
		{ID: ActionDependenciesRemove, Label: l10n.Tr("action.remove"), Keys: []KeyBinding{runeBinding('r')}, Pages: []string{"dependencies"}, Available: func() bool {
			return a.activeDependencies != nil && a.activeDependencies.Current.HasFocus() && a.activeDependencies.Current.GetItemCount() > 0
		}},
		{ID: ActionDependenciesClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"dependencies"}, Available: always},

		{ID: ActionSearchSwitchFocus, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: []string{"search"}, Available: always},
		{ID: ActionSearchOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"search"}, Available: func() bool {
			return a.activeSearch != nil && a.activeSearch.Results.HasFocus()
		}},
		{ID: ActionSearchClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"search"}, Available: always},

		{ID: ActionDiagnosticsReload, Label: l10n.Tr("action.reload"), Keys: []KeyBinding{runeBinding('r')}, Pages: []string{"diagnostics"}, Available: always},
		{ID: ActionDiagnosticsClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"diagnostics"}, Available: always},

		{ID: ActionTrashRestore, Label: l10n.Tr("action.restore"), Keys: []KeyBinding{{Key: tcell.KeyEnter}, runeBinding('r')}, Pages: []string{"trash", "group-trash"}, Available: always},
		{ID: ActionTrashClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"trash", "group-trash"}, Available: always},

		{ID: ActionSettingsSwitchFocus, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: []string{"settings"}, Available: always},
		{ID: ActionSettingsActivate, Label: l10n.Tr("action.activate"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"settings"}, Available: always},
		{ID: ActionSettingsClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"settings"}, Available: always},

		{ID: ActionAgentSelectionOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"agent-selection"}, Available: always},
		{ID: ActionAgentSelectionClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"agent-selection"}, Available: always},

		{ID: ActionBlockedWorkScroll, Label: l10n.Tr("action.scroll"), Keys: []KeyBinding{{Key: tcell.KeyUp}, {Key: tcell.KeyDown}}, Pages: []string{"blocked-work"}, Available: always},
		{ID: ActionBlockedWorkClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"blocked-work"}, Available: always},

		{ID: ActionAgentSend, Label: l10n.Tr("action.send"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"agent"}, Available: always},
		{ID: ActionAgentCancelRun, Label: l10n.Tr("action.cancel"), Keys: []KeyBinding{{Key: tcell.KeyCtrlX}}, Pages: []string{"agent"}, Available: always},
		{ID: ActionAgentReconnect, Label: l10n.Tr("action.reconnect"), Keys: []KeyBinding{{Key: tcell.KeyCtrlR}}, Pages: []string{"agent"}, Available: always},
		{ID: ActionAgentClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"agent"}, Available: always},

		{ID: ActionHelpClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}, runeBinding('?')}, Pages: []string{"help"}, Available: always},
	}
}
