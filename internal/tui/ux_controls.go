package tui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/ux"
	"github.com/rivo/tview"
)

type uxControlAdapter struct {
	id        string
	role      string
	primitive tview.Primitive
	label     func() string
	value     func() string
	text      func() string
	enabled   func() bool
	visible   bool
}

func (a *App) UXControls() []ux.ControlSnapshot {
	adapters := a.uxControlAdapters()
	controls := make([]ux.ControlSnapshot, 0, len(adapters))
	clips := a.uxActiveViewport()
	for _, adapter := range adapters {
		x, y, width, height := adapter.primitive.GetRect()
		enabled := true
		if adapter.enabled != nil {
			enabled = adapter.enabled()
		}
		text := ""
		if adapter.text != nil {
			text = adapter.text()
		}
		visible := adapter.visible && width > 0 && height > 0
		if visible && len(clips) > 0 {
			inside := false
			for _, clip := range clips {
				if rectanglesOverlap(x, y, width, height, clip.X, clip.Y, clip.Width, clip.Height) {
					inside = true
					break
				}
			}
			visible = inside
		}
		controls = append(controls, ux.ControlSnapshot{
			ControlID: adapter.id, Role: adapter.role, Label: adapter.label(), Value: adapter.value(), Text: text,
			Bounds: ux.Rectangle{X: x, Y: y, Width: width, Height: height}, Enabled: enabled,
			Visible: visible, Focused: adapter.primitive.HasFocus(),
			Style: ux.StyleSnapshot{Role: adapter.role},
		})
	}
	sort.Slice(controls, func(i, j int) bool { return controls[i].ControlID < controls[j].ControlID })
	return controls
}

// uxActiveViewport returns the screen regions that clip control visibility for
// the active screen. A control is visible only while its bounds overlap one of
// the regions, so form items scrolled out of their form stay invisible while
// controls living outside the form (the settings button bar, the sources
// column) keep their own region instead of inheriting the form's.
func (a *App) uxActiveViewport() []ux.Rectangle {
	frontPage := a.frontPage()
	if frontPage == "regression-plan-form" && a.activeRegressionPlanForm != nil {
		form := a.activeRegressionPlanForm
		regions := []ux.Rectangle{}
		if x, y, width, height := form.Form.GetInnerRect(); width > 0 && height > 0 {
			regions = append(regions, ux.Rectangle{X: x, Y: y, Width: width, Height: height})
		}
		if x, y, width, height := form.Cases.GetRect(); width > 0 && height > 0 {
			regions = append(regions, ux.Rectangle{X: x, Y: y, Width: width, Height: height})
		}
		return regions
	}
	if frontPage == "regression-case-form" && a.activeRegressionCaseForm != nil {
		x, y, width, height := a.activeRegressionCaseForm.Form.GetInnerRect()
		if width > 0 && height > 0 {
			return []ux.Rectangle{{X: x, Y: y, Width: width, Height: height}}
		}
		return nil
	}
	if a.activeForm != nil {
		x, y, width, height := a.activeForm.Form.GetInnerRect()
		return []ux.Rectangle{{X: x, Y: y, Width: width, Height: height}}
	}
	if a.activeSearch != nil {
		x, y, width, height := a.activeSearch.Layout.GetRect()
		return []ux.Rectangle{{X: x, Y: y, Width: width, Height: height}}
	}
	if a.activeSettings != nil {
		regions := []ux.Rectangle{}
		x, y, width, height := a.activeSettings.Form.GetInnerRect()
		regions = append(regions, ux.Rectangle{X: x, Y: y, Width: width, Height: height})
		if x, y, width, height := a.activeSettings.ButtonBar.GetRect(); width > 0 && height > 0 {
			regions = append(regions, ux.Rectangle{X: x, Y: y, Width: width, Height: height})
		}
		if x, y, width, height := a.activeSettings.Sources.GetRect(); width > 0 && height > 0 {
			regions = append(regions, ux.Rectangle{X: x, Y: y, Width: width, Height: height})
		}
		return regions
	}
	return nil
}

func rectanglesOverlap(leftX, leftY, leftWidth, leftHeight, rightX, rightY, rightWidth, rightHeight int) bool {
	return leftX < rightX+rightWidth && leftX+leftWidth > rightX && leftY < rightY+rightHeight && leftY+leftHeight > rightY
}

func (a *App) uxControlAdapters() []uxControlAdapter {
	mainVisible := a.activeForm == nil && a.activeSearch == nil && a.activeSettings == nil &&
		a.activeRegressionPlanForm == nil && a.activeRegressionCaseForm == nil
	frontPage := a.frontPage()
	adapters := []uxControlAdapter{
		primitiveUXControl("main.entities", "tree", "Entities", a.Tree, func() string { return string(a.selected) }, mainVisible),
		primitiveUXControl("main.details", "details", "Details", a.Details, func() string { return a.Details.GetText(false) }, mainVisible),
		primitiveUXControl("main.dependencies", "dependencies", "Dependencies", a.Dependencies, func() string { return a.Dependencies.GetText(false) }, mainVisible),
	}
	// A tree's Value is only the selected entity ID; expose the rendered
	// node lines as Text so visibility criteria can match tree content.
	for i := range adapters {
		if adapters[i].id == "main.entities" {
			adapters[i].text = func() string { return expandedTreeText(a.Tree.GetRoot()) }
		}
	}
	if editor := a.activeDependencies; editor != nil {
		visible := a.frontPage() == "dependencies"
		listValue := func(list *tview.List) func() string {
			return func() string {
				index := list.GetCurrentItem()
				if index < 0 || index >= list.GetItemCount() {
					return ""
				}
				main, _ := list.GetItemText(index)
				return main
			}
		}
		listText := func(list *tview.List) func() string {
			return func() string {
				labels := make([]string, 0, list.GetItemCount())
				for index := 0; index < list.GetItemCount(); index++ {
					main, _ := list.GetItemText(index)
					labels = append(labels, main)
				}
				return strings.Join(labels, "\n")
			}
		}
		candidates := primitiveUXControl("dependencies.candidates", "list", strings.TrimSpace(l10n.Tr("tui.candidates")), editor.Candidates, listValue(editor.Candidates), visible)
		candidates.text = listText(editor.Candidates)
		current := primitiveUXControl("dependencies.current", "list", strings.TrimSpace(l10n.Tr("tui.current_dependencies")), editor.Current, listValue(editor.Current), visible)
		current.text = listText(editor.Current)
		adapters = append(adapters, candidates, current)
	}
	if form := a.activeForm; form != nil {
		switch form.mode {
		case formCreate:
			adapters = append(adapters,
				formItemUXControl("entity-form.kind", "selector", form.kind),
				formItemUXControl("entity-form.title", "input", form.title),
				formItemUXControl("entity-form.description", "text", form.description),
				formItemUXControl("entity-form.priority", "number", form.priority),
				formItemUXControl("entity-form.parent", "selector", form.parent),
			)
		case formEdit:
			adapters = append(adapters,
				formItemUXControl("entity-form.title", "input", form.title),
				formItemUXControl("entity-form.description", "text", form.description),
				formItemUXControl("entity-form.priority", "number", form.priority),
			)
			if kind := currentKindIndex(form.kind); kind == kindIndex(domain.KindSubtask) || kind == kindIndex(domain.KindBug) {
				adapters = append(adapters, formItemUXControl("entity-form.result", "input", form.result))
			}
		case formMove:
			adapters = append(adapters, formItemUXControl("entity-form.parent", "selector", form.parent))
		}
		adapters = append(adapters,
			buttonUXControl("entity-form.save", form.saveButton),
			buttonUXControl("entity-form.cancel", form.cancelButton),
		)
	}
	if search := a.activeSearch; search != nil {
		adapters = append(adapters,
			formItemUXControl("search.query", "search", search.Query),
			primitiveUXControl("search.filters", "form", "Filters and view", search.Controls, func() string { return "" }, true),
			primitiveUXControl("search.results", "table", "Results", search.Results, func() string {
				row, _ := search.Results.GetSelection()
				return strconv.Itoa(row)
			}, true),
			primitiveUXControl("search.preview", "preview", "Preview", search.Preview, func() string { return search.Preview.GetText(false) }, true),
		)
	}
	if settings := a.activeSettings; settings != nil {
		adapters = append(adapters,
			formItemUXControl("settings.scope", "selector", settings.Scope),
			formItemUXControl("settings.locale", "selector", settings.Locale),
			formItemUXControl("settings.theme", "selector", settings.Theme),
			formItemUXControl("settings.nerdfont", "selector", settings.NerdFont),
			formItemUXControl("settings.scrollbars", "checkbox", settings.Scrollbars),
			formItemUXControl("settings.search.sort", "input", settings.SearchSort),
			formItemUXControl("settings.search.group", "input", settings.SearchGroup),
			formItemUXControl("settings.search.limit", "number", settings.SearchLimit),
			formItemUXControl("settings.agents", "selector", settings.AgentsList),
			formItemUXControl("settings.keys", "yaml", settings.Keys),
			formItemUXControl("settings.reset-key", "selector", settings.ResetKey),
			primitiveUXControl("settings.sources", "sources", "Sources", settings.Sources, func() string { return settings.Sources.GetText(true) }, true),
			buttonUXControl("settings.save", settings.saveButton),
			buttonUXControl("settings.apply-session", settings.applySessionButton),
			buttonUXControl("settings.reset", settings.resetButton),
			buttonUXControl("settings.cancel", settings.cancelButton),
		)
		for _, kind := range defaultPriorityKinds {
			adapters = append(adapters, formItemUXControl("settings.default-priority."+string(kind), "number", settings.DefaultPriorities[kind]))
		}
		// A drop-down's Value is only the selected option; expose the full
		// option list as Text so availability criteria can match themes that
		// are selectable without being the current selection.
		for i := range adapters {
			if adapters[i].id == "settings.theme" {
				adapters[i].text = func() string {
					labels := make([]string, 0, len(settings.themes))
					for _, available := range settings.themes {
						labels = append(labels, available.DisplayName())
					}
					return strings.Join(labels, "\n")
				}
			}
		}
	}
	if plan := a.activeRegressionPlanForm; plan != nil {
		visible := frontPage == "regression-plan-form"
		itemControl := func(id, role string, item tview.FormItem) uxControlAdapter {
			control := formItemUXControl(id, role, item)
			control.visible = visible
			return control
		}
		buttonControl := func(id string, button *tview.Button) uxControlAdapter {
			control := buttonUXControl(id, button)
			control.visible = visible
			return control
		}
		cases := primitiveUXControl("regression-plan-form.cases", "list", strings.TrimSpace(l10n.Tr("tui.regression_cases")), plan.Cases, func() string {
			index := plan.Cases.GetCurrentItem()
			if index < 0 || index >= plan.Cases.GetItemCount() {
				return ""
			}
			main, _ := plan.Cases.GetItemText(index)
			return main
		}, visible)
		cases.text = func() string {
			labels := make([]string, 0, plan.Cases.GetItemCount())
			for index := 0; index < plan.Cases.GetItemCount(); index++ {
				main, _ := plan.Cases.GetItemText(index)
				labels = append(labels, main)
			}
			return strings.Join(labels, "\n")
		}
		adapters = append(adapters,
			itemControl("regression-plan-form.title", "input", plan.title),
			itemControl("regression-plan-form.description", "text", plan.description),
			cases,
			buttonControl("regression-plan-form.save", plan.saveButton),
			buttonControl("regression-plan-form.cancel", plan.cancelButton),
		)
	}
	if editor := a.activeRegressionCaseForm; editor != nil {
		visible := frontPage == "regression-case-form"
		itemControl := func(id, role string, item tview.FormItem) uxControlAdapter {
			control := formItemUXControl(id, role, item)
			control.visible = visible
			return control
		}
		buttonControl := func(id string, button *tview.Button) uxControlAdapter {
			control := buttonUXControl(id, button)
			control.visible = visible
			return control
		}
		adapters = append(adapters,
			itemControl("regression-case-form.title", "input", editor.title),
			itemControl("regression-case-form.preconditions", "text", editor.preconditions),
			itemControl("regression-case-form.steps", "text", editor.steps),
			itemControl("regression-case-form.expected", "text", editor.expected),
			itemControl("regression-case-form.priority", "number", editor.priority),
			itemControl("regression-case-form.enabled", "checkbox", editor.enabled),
			buttonControl("regression-case-form.save", editor.Form.GetButton(0)),
			buttonControl("regression-case-form.cancel", editor.Form.GetButton(1)),
		)
	}
	for i := range adapters {
		if _, ok := adapters[i].primitive.(tview.FormItem); ok {
			id := adapters[i].id
			adapters[i].enabled = func() bool { return !a.uxDisabled[id] }
		}
	}
	return adapters
}

func (a *App) SetUXControlEnabled(controlID string, enabled bool) error {
	for _, adapter := range a.uxControlAdapters() {
		if adapter.id != controlID {
			continue
		}
		switch primitive := adapter.primitive.(type) {
		case tview.FormItem:
			primitive.SetDisabled(!enabled)
		case *tview.Button:
			primitive.SetDisabled(!enabled)
		default:
			return fmt.Errorf("control %q cannot be disabled", controlID)
		}
		a.uxDisabled[controlID] = !enabled
		return nil
	}
	return fmt.Errorf("unknown UX control %q", controlID)
}

func primitiveUXControl(id, role, label string, primitive tview.Primitive, value func() string, visible bool) uxControlAdapter {
	return uxControlAdapter{id: id, role: role, primitive: primitive, label: func() string { return label }, value: value, visible: visible}
}

// expandedTreeText joins the texts of all expanded tree nodes so criteria can
// verify that an entity is present in the tree; scrolling may hide nodes from
// the screen while they stay listed here.
func expandedTreeText(root *tview.TreeNode) string {
	if root == nil {
		return ""
	}
	var lines []string
	var walk func(node *tview.TreeNode)
	walk = func(node *tview.TreeNode) {
		lines = append(lines, node.GetText())
		if node.IsExpanded() {
			for _, child := range node.GetChildren() {
				walk(child)
			}
		}
	}
	walk(root)
	return strings.Join(lines, "\n")
}

func formItemUXControl(id, role string, item tview.FormItem) uxControlAdapter {
	return uxControlAdapter{
		id: id, role: role, primitive: item, label: item.GetLabel, value: func() string {
			switch field := item.(type) {
			case *scrollableTextArea:
				return field.GetText()
			case *tview.InputField:
				return field.GetText()
			case *tview.DropDown:
				_, value := field.GetCurrentOption()
				return value
			case *tview.TextArea:
				return field.GetText()
			case *tview.Checkbox:
				return strconv.FormatBool(field.IsChecked())
			default:
				return ""
			}
		}, visible: true,
	}
}

func buttonUXControl(id string, button *tview.Button) uxControlAdapter {
	return uxControlAdapter{
		id: id, role: "button", primitive: button, label: button.GetLabel, value: func() string { return "" },
		enabled: func() bool { return !button.IsDisabled() }, visible: true,
	}
}
