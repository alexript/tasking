package tui

import (
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/gdamore/tcell/v2"
)

const (
	ActionUXResourcesOpen       ActionID = "ux.resources.open"
	ActionUXResourcesCreate     ActionID = "ux.resources.create"
	ActionUXResourcesRelations  ActionID = "ux.resources.relations"
	ActionUXResourcesFilterDown ActionID = "ux.resources.filter_down"
	ActionUXClose               ActionID = "ux.close"
	ActionUXRelationsOpen       ActionID = "ux.relations.open"
	ActionUXReportClose         ActionID = "ux.report.close"

	ActionUXBaselineOpenPersonaScenario ActionID = "ux.baseline.open_resource"
	ActionUXBaselineNext                ActionID = "ux.baseline.next"
	ActionUXBaselineUpdate              ActionID = "ux.baseline.update"
	ActionUXBaselineReplay              ActionID = "ux.baseline.replay"
	ActionUXBaselineCompare             ActionID = "ux.baseline.compare"

	ActionUXBaselineSaveCtrlS    ActionID = "ux.baseline_save.save"
	ActionUXBaselineSaveFilterD  ActionID = "ux.baseline_save.filter_down"
	ActionUXBaselineSaveFilterUp ActionID = "ux.baseline_save.filter_up"
	ActionUXBaselineSaveCopy     ActionID = "ux.baseline_save.copy"
	ActionUXBaselineSavePick     ActionID = "ux.baseline_save.pick"
	ActionUXBaselineSaveFormTab  ActionID = "ux.baseline_save.form_tab"

	ActionUXCompareFilterDown ActionID = "ux.compare.filter_down"
	ActionUXCompareFilterUp   ActionID = "ux.compare.filter_up"

	ActionResourceSave       ActionID = "resource.save"
	ActionResourcePreview    ActionID = "resource.preview"
	ActionResourceDuplicate  ActionID = "resource.duplicate"
	ActionResourceArchive    ActionID = "resource.archive"
	ActionResourceClose      ActionID = "resource.close"
	ActionResourceIssueEnter ActionID = "resource.issue_open"

	ActionResourceConflictReload    ActionID = "resource.conflict_reload"
	ActionResourceConflictOverwrite ActionID = "resource.conflict_overwrite"
	ActionResourceConflictBack      ActionID = "resource.conflict_back"
	ActionResourcePreviewBack       ActionID = "resource.preview_back"
	ActionResourceSaveConfirm       ActionID = "resource.save_confirm"
	ActionResourceSaveRevert        ActionID = "resource.save_revert"

	ActionUXFormTab        ActionID = "ux.form.tab"
	ActionUXFormEnter      ActionID = "ux.form.enter"
	ActionUXFormEsc        ActionID = "ux.form.esc"
	ActionUXFormPreview    ActionID = "ux.form.preview"
	ActionUXFormDuplicate  ActionID = "ux.form.duplicate"
	ActionPersonaSmoke     ActionID = "persona.form.smoke"
	ActionScenarioSmoke    ActionID = "scenario.form.smoke"
	ActionScenarioFixture  ActionID = "scenario.form.fixture"
	ActionScenarioCriteria ActionID = "scenario.form.criteria"

	ActionPersonaGoalAdd     ActionID = "persona.goal.add"
	ActionPersonaGoalDelete  ActionID = "persona.goal.delete"
	ActionPersonaGoalReorder ActionID = "persona.goal.reorder"

	ActionListItemFormTab    ActionID = "list_item.form.tab"
	ActionListItemFormEsc    ActionID = "list_item.form.esc"
	ActionListItemFormEnter  ActionID = "list_item.form.enter"
	ActionListItemAdd        ActionID = "list_item.add"
	ActionListItemDuplicate  ActionID = "list_item.duplicate"
	ActionListItemDelete     ActionID = "list_item.delete"
	ActionListItemReorder    ActionID = "list_item.reorder"
	ActionResourcePreviewEsc ActionID = "resource_form.preview_close"
	ActionSmokeIssuesClose   ActionID = "smoke.issues_close"
	ActionSmokePickOpen      ActionID = "smoke.pick_open"
	ActionSmokePickSize      ActionID = "smoke.pick_size"
	ActionSmokePickCancel    ActionID = "smoke.pick_cancel"
	ActionSmokeFinish        ActionID = "smoke.finish"
)

func uxScreenBindings(a *App) []ScreenBinding {
	always := func() bool { return true }
	personaGoalsFocused := func() bool {
		return a.activePersonaForm != nil && a.activePersonaForm.goalsList.HasFocus()
	}
	criteriaListFocused := func() bool {
		return a.activeCriteriaForm != nil && a.activeCriteriaForm.List.HasFocus()
	}
	fixtureListFocused := func() bool {
		return a.activeFixtureForm != nil && a.activeFixtureForm.List.HasFocus()
	}
	criteriaOrFixtureList := func() bool { return criteriaListFocused() || fixtureListFocused() }
	personaOrScenarioForm := []string{"persona-form", "scenario-form"}
	criteriaOrFixtureForm := []string{"criteria-form", "fixture-form"}
	listItemNav := func() []ScreenBinding {
		return []ScreenBinding{
			{ID: ActionListItemFormTab, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: criteriaOrFixtureForm, Available: always},
			{ID: ActionListItemFormEsc, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: criteriaOrFixtureForm, Available: always},
			{ID: ActionListItemFormEnter, Label: l10n.Tr("action.activate"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: criteriaOrFixtureForm, Available: always},
			{ID: ActionListItemAdd, Label: l10n.Tr("action.add"), Keys: []KeyBinding{runeBinding('n')}, Pages: criteriaOrFixtureForm, Available: func() bool { return criteriaOrFixtureList() }},
			{ID: ActionListItemDuplicate, Label: l10n.Tr("tui.duplicate"), Keys: []KeyBinding{{Key: tcell.KeyCtrlD}}, Pages: criteriaOrFixtureForm, Available: func() bool { return criteriaOrFixtureList() }},
			{ID: ActionListItemDelete, Label: l10n.Tr("action.delete"), Keys: []KeyBinding{{Key: tcell.KeyDelete}}, Pages: criteriaOrFixtureForm, Available: func() bool { return criteriaOrFixtureList() }},
			{ID: ActionListItemReorder, Label: l10n.Tr("action.regression_case_reorder"), Keys: []KeyBinding{{Key: tcell.KeyUp, Mod: tcell.ModCtrl}, {Key: tcell.KeyDown, Mod: tcell.ModCtrl}}, Pages: criteriaOrFixtureForm, Available: func() bool { return criteriaOrFixtureList() }},
		}
	}
	bindings := []ScreenBinding{
		{ID: ActionUXResourcesOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"ux-resources"}, Available: func() bool {
			return a.activeUXResources != nil && a.activeUXResources.List.HasFocus()
		}},
		{ID: ActionUXResourcesCreate, Label: l10n.Tr("action.create"), Keys: []KeyBinding{{Key: tcell.KeyInsert}}, Pages: []string{"ux-resources"}, Available: always},
		{ID: ActionUXResourcesRelations, Label: l10n.Tr("action.relations"), Keys: []KeyBinding{runeBinding('v')}, Pages: []string{"ux-resources"}, Available: func() bool {
			return a.activeUXResources != nil && !a.activeUXResources.Filter.HasFocus()
		}},
		{ID: ActionUXResourcesFilterDown, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyDown}}, Pages: []string{"ux-resources"}, Available: func() bool {
			return a.activeUXResources != nil && a.activeUXResources.Filter.HasFocus()
		}},
		{ID: ActionUXClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"ux-resources", "ux-relations", "ux-baseline", "ux-baseline-save", "ux-compare", "ux-replay"}, Available: always},
		{ID: ActionUXRelationsOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"ux-relations"}, Available: always},
		{ID: ActionUXReportClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"ux-report-*"}, Available: always},

		{ID: ActionUXBaselineOpenPersonaScenario, Label: l10n.Tr("action.open"), Keys: []KeyBinding{runeBinding('p'), runeBinding('s')}, Pages: []string{"ux-baseline"}, Available: always},
		{ID: ActionUXBaselineNext, Label: l10n.Tr("action.next"), Keys: []KeyBinding{runeBinding('b')}, Pages: []string{"ux-baseline"}, Available: always},
		{ID: ActionUXBaselineUpdate, Label: l10n.Tr("action.edit"), Keys: []KeyBinding{runeBinding('u')}, Pages: []string{"ux-baseline"}, Available: always},
		{ID: ActionUXBaselineReplay, Label: l10n.Tr("action.replay"), Keys: []KeyBinding{runeBinding('r')}, Pages: []string{"ux-baseline"}, Available: always},
		{ID: ActionUXBaselineCompare, Label: l10n.Tr("action.compare"), Keys: []KeyBinding{runeBinding('c')}, Pages: []string{"ux-baseline"}, Available: always},

		{ID: ActionUXBaselineSaveCtrlS, Label: l10n.Tr("action.save"), Keys: []KeyBinding{{Key: tcell.KeyCtrlS}}, Pages: []string{"ux-baseline-save"}, Available: always},
		{ID: ActionUXBaselineSaveFilterD, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyDown}}, Pages: []string{"ux-baseline-save"}, Available: func() bool {
			return a.activeUXBaselineSave != nil && a.activeUXBaselineSave.Filter.HasFocus()
		}},
		{ID: ActionUXBaselineSaveFilterUp, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyUp}}, Pages: []string{"ux-baseline-save"}, Available: func() bool {
			return a.activeUXBaselineSave != nil && a.activeUXBaselineSave.List.HasFocus() && a.activeUXBaselineSave.List.GetCurrentItem() == 0
		}},
		{ID: ActionUXBaselineSaveCopy, Label: strings.TrimSpace(l10n.Tr("tui.ux_baseline_create_copy")), Keys: []KeyBinding{runeBinding('c')}, Pages: []string{"ux-baseline-save"}, Available: func() bool {
			return a.activeUXBaselineSave != nil && a.activeUXBaselineSave.List.HasFocus()
		}},
		{ID: ActionUXBaselineSavePick, Label: l10n.Tr("action.select"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"ux-baseline-save"}, Available: func() bool {
			return a.activeUXBaselineSave != nil && a.activeUXBaselineSave.List.HasFocus()
		}},
		{ID: ActionUXBaselineSaveFormTab, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: []string{"ux-baseline-save"}, Available: func() bool {
			if a.activeUXBaselineSave == nil {
				return false
			}
			return !a.activeUXBaselineSave.Filter.HasFocus() && !a.activeUXBaselineSave.List.HasFocus()
		}},

		{ID: ActionUXCompareFilterDown, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyDown}}, Pages: []string{"ux-compare"}, Available: func() bool {
			return a.activeUXCompare != nil && a.activeUXCompare.Filter.HasFocus()
		}},
		{ID: ActionUXCompareFilterUp, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyUp}}, Pages: []string{"ux-compare"}, Available: func() bool {
			return a.activeUXCompare != nil && a.activeUXCompare.List.HasFocus() && a.activeUXCompare.List.GetCurrentItem() == 0
		}},

		{ID: ActionResourceSave, Label: l10n.Tr("action.save"), Keys: []KeyBinding{{Key: tcell.KeyCtrlS}}, Pages: []string{"resource"}, Available: always},
		{ID: ActionResourcePreview, Label: l10n.Tr("action.focus_preview"), Keys: []KeyBinding{{Key: tcell.KeyCtrlP}}, Pages: []string{"resource"}, Available: always},
		{ID: ActionResourceDuplicate, Label: l10n.Tr("tui.duplicate"), Keys: []KeyBinding{{Key: tcell.KeyCtrlD}}, Pages: []string{"resource"}, Available: always},
		{ID: ActionResourceArchive, Label: l10n.Tr("action.archive"), Keys: []KeyBinding{{Key: tcell.KeyCtrlX}}, Pages: []string{"resource"}, Available: always},
		{ID: ActionResourceClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"resource"}, Available: always},
		{ID: ActionResourceIssueEnter, Label: l10n.Tr("action.select"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"resource"}, Available: func() bool {
			return a.activeResource != nil && a.activeResource.Issues.HasFocus()
		}},

		{ID: ActionResourceConflictReload, Label: l10n.Tr("action.reload"), Keys: []KeyBinding{{Key: tcell.KeyCtrlR}}, Pages: []string{"resource-conflict"}, Available: always},
		{ID: ActionResourceConflictOverwrite, Label: l10n.Tr("action.overwrite"), Keys: []KeyBinding{{Key: tcell.KeyCtrlO}}, Pages: []string{"resource-conflict"}, Available: always},
		{ID: ActionResourceConflictBack, Label: l10n.Tr("action.back"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"resource-conflict"}, Available: always},
		{ID: ActionResourcePreviewBack, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}, {Key: tcell.KeyCtrlP}}, Pages: []string{"resource-preview"}, Available: always},
		{ID: ActionResourceSaveConfirm, Label: l10n.Tr("action.save"), Keys: []KeyBinding{{Key: tcell.KeyCtrlS}, {Key: tcell.KeyEnter}}, Pages: []string{"resource-save"}, Available: always},
		{ID: ActionResourceSaveRevert, Label: l10n.Tr("action.revert"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"resource-save"}, Available: always},

		{ID: ActionUXFormTab, Label: l10n.Tr("action.switch_focus"), Keys: []KeyBinding{{Key: tcell.KeyTab}, {Key: tcell.KeyBacktab}}, Pages: personaOrScenarioForm, Available: always},
		{ID: ActionUXFormEnter, Label: l10n.Tr("action.activate"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: personaOrScenarioForm, Available: always},
		{ID: ActionUXFormEsc, Label: l10n.Tr("action.cancel"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: personaOrScenarioForm, Available: always},
		{ID: ActionUXFormPreview, Label: l10n.Tr("action.focus_preview"), Keys: []KeyBinding{{Key: tcell.KeyCtrlP}}, Pages: personaOrScenarioForm, Available: always},
		{ID: ActionUXFormDuplicate, Label: l10n.Tr("tui.duplicate"), Keys: []KeyBinding{{Key: tcell.KeyCtrlD}}, Pages: personaOrScenarioForm, Available: always},
		{ID: ActionPersonaSmoke, Label: strings.TrimSpace(l10n.Tr("tui.persona_smoke")), Keys: []KeyBinding{{Key: tcell.KeyCtrlT}}, Pages: []string{"persona-form"}, Available: always},
		{ID: ActionScenarioSmoke, Label: strings.TrimSpace(l10n.Tr("tui.scenario_smoke")), Keys: []KeyBinding{{Key: tcell.KeyCtrlT}}, Pages: []string{"scenario-form"}, Available: always},
		{ID: ActionScenarioFixture, Label: l10n.Tr("action.fixture"), Keys: []KeyBinding{{Key: tcell.KeyCtrlF}}, Pages: []string{"scenario-form"}, Available: always},
		{ID: ActionScenarioCriteria, Label: l10n.Tr("action.criteria"), Keys: []KeyBinding{{Key: tcell.KeyCtrlK}}, Pages: []string{"scenario-form"}, Available: always},

		{ID: ActionPersonaGoalAdd, Label: l10n.Tr("action.add"), Keys: []KeyBinding{runeBinding('n')}, Pages: []string{"persona-form"}, Available: personaGoalsFocused},
		{ID: ActionPersonaGoalDelete, Label: l10n.Tr("action.delete"), Keys: []KeyBinding{{Key: tcell.KeyDelete}}, Pages: []string{"persona-form"}, Available: personaGoalsFocused},
		{ID: ActionPersonaGoalReorder, Label: l10n.Tr("action.regression_case_reorder"), Keys: []KeyBinding{{Key: tcell.KeyUp, Mod: tcell.ModCtrl}, {Key: tcell.KeyDown, Mod: tcell.ModCtrl}}, Pages: []string{"persona-form"}, Available: personaGoalsFocused},

		{ID: ActionResourcePreviewEsc, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEscape}, {Key: tcell.KeyCtrlP}}, Pages: []string{"persona-preview", "scenario-preview"}, Available: always},
		{ID: ActionSmokeIssuesClose, Label: l10n.Tr("action.close"), Keys: []KeyBinding{{Key: tcell.KeyEnter}, {Key: tcell.KeyEscape}}, Pages: []string{"persona-smoke-issues", "scenario-smoke-issues"}, Available: always},
		{ID: ActionSmokePickOpen, Label: l10n.Tr("action.open"), Keys: []KeyBinding{{Key: tcell.KeyEnter}}, Pages: []string{"persona-smoke-pick", "scenario-smoke-pick"}, Available: always},
		{ID: ActionSmokePickSize, Label: l10n.Tr("action.size"), Keys: []KeyBinding{runeBinding('s')}, Pages: []string{"persona-smoke-pick", "scenario-smoke-pick"}, Available: always},
		{ID: ActionSmokePickCancel, Label: l10n.Tr("action.cancel"), Keys: []KeyBinding{{Key: tcell.KeyEscape}}, Pages: []string{"persona-smoke-pick", "scenario-smoke-pick"}, Available: always},
		{ID: ActionSmokeFinish, Label: l10n.Tr("action.finish"), Keys: []KeyBinding{{Key: tcell.KeyEnter}, {Key: tcell.KeyEscape}}, Pages: []string{"persona-smoke", "scenario-smoke"}, Available: always},
	}
	return append(bindings, listItemNav()...)
}
