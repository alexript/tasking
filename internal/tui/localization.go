package tui

import (
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
)

func localizedKindOptions() []string {
	kinds := []domain.Kind{domain.KindEpic, domain.KindStory, domain.KindTask, domain.KindSubtask, domain.KindBug}
	options := make([]string, len(kinds))
	for index, kind := range kinds {
		options[index] = kindLabel(kind)
	}
	return options
}

func localizedGroupOptions() []string {
	values := []string{"none", "parent", "kind", "state", "priority"}
	options := make([]string, len(values))
	for index, value := range values {
		options[index] = l10n.Tr("group." + value)
	}
	return options
}

func localizedSortOptions() []string {
	values := []string{"relevance", "priority", "title", "id", "created", "updated", "dependencies"}
	options := make([]string, len(values))
	for index, value := range values {
		options[index] = l10n.Tr("sort." + value)
	}
	return options
}

var actionLabelKeys = map[ActionID]string{
	ActionParent: "action.parent", ActionChild: "action.child", ActionExpand: "action.expand",
	ActionCollapse: "action.collapse", ActionTreeNarrower: "action.narrower", ActionTreeWider: "action.wider",
	ActionDependency: "action.dependency", ActionBlocked: "action.blocked", ActionQuit: "action.quit",
	ActionCreate: "action.create", ActionEdit: "action.edit", ActionMove: "action.move",
	ActionGroupCreate: "action.group_create", ActionGroupRename: "action.group_rename", ActionGroupTrash: "action.group_trash", ActionGroupAssign: "action.group_assign",
	ActionToggleComplete: "action.complete", ActionDelete: "action.delete", ActionTrash: "action.trash",
	ActionDependencies: "action.dependencies", ActionSearch: "action.search", ActionSettings: "action.settings",
	ActionAgent: "tui.agent_entity", ActionProjectAgent: "tui.agent_project", ActionPickWork: "tui.agent_recommended",
	ActionDiagnostics: "action.diagnostics", ActionHelp: "action.help", ActionDocuments: "action.documents", ActionReady: "action.ready",
}

func (a *App) applyLocalizedText() {
	for id, key := range actionLabelKeys {
		a.Actions.SetLabel(id, l10n.Tr(key))
	}
	a.Status.SetHints(a.Actions.Hints())
	a.Tree.SetTitle(a.symbolTitle(kindIcons[domain.KindEpic], l10n.Tr("tui.entities")))
	a.Details.SetTitle(a.symbolTitle(kindIcons[domain.KindStory], l10n.Tr("tui.details")))
	a.Dependencies.SetTitle(a.symbolTitle(iconForAction(ActionDependencies), l10n.Tr("tui.dependencies")))
	if a.mode != "" {
		a.setMode(a.mode)
	}
	a.Refresh()
	if a.activeGroupForm != nil {
		a.activeGroupForm.localize()
	}
	if a.activeEpicGroupForm != nil {
		a.activeEpicGroupForm.localize()
	}
	if a.activeSettings != nil {
		a.activeSettings.localize()
	}
}
