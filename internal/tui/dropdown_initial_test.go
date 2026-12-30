package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func drawStandaloneForm(t *testing.T, form *focusedForm, width, height int) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Fini)
	screen.SetSize(width, height)
	form.SetRect(0, 0, width, height)
	form.Draw(screen)
	screen.Show()
	return screen
}

func requireInitialDropDownValues(t *testing.T, name string, form *focusedForm, content string) {
	t.Helper()
	found := 0
	for i := 0; i < form.GetFormItemCount(); i++ {
		item := form.GetFormItem(i)
		dd, ok := baseFormPrimitive(item).(*tview.DropDown)
		if !ok {
			continue
		}
		if dd.GetOptionCount() == 0 {
			continue
		}
		found++
		index, text := dd.GetCurrentOption()
		if index < 0 || strings.TrimSpace(text) == "" {
			t.Fatalf("%s dropdown #%d (%q) initial option = (%d, %q), want non-empty", name, i, item.GetLabel(), index, text)
		}
		_, y, _, h := item.GetRect()
		innerX, innerY, innerW, innerH := form.GetInnerRect()
		labelWidth := formLabelWidth(form)
		_, fieldEnd, okExtent := drawnFieldExtent(item, labelWidth, innerX, innerW)
		fieldCells := fieldEnd - (innerX + labelWidth) + 1
		if y >= innerY && y+h <= innerY+innerH && okExtent && fieldCells >= tview.TaggedStringWidth(strings.TrimSpace(text)) {
			if !strings.Contains(content, strings.TrimSpace(text)) {
				t.Fatalf("%s dropdown #%d (%q) value %q not visible on first render:\n%s", name, i, item.GetLabel(), text, content)
			}
		}
	}
	if found == 0 {
		t.Fatalf("%s form had no drop-downs to verify", name)
	}
}

func TestDropDownsShowInitialValueOnFirstRender(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, task := newTestApp(t)

			search := app.ShowSearch()
			searchScreen := newDrawnSimulation(t, app, size.width, size.height)
			searchContent := simulationText(searchScreen, size.width, size.height)
			requireInitialDropDownValues(t, "search", search.Controls, searchContent)
			if !strings.Contains(searchContent, l10n.Tr("tui.all")) {
				t.Fatalf("search first render does not show %q option on screen:\n%s", l10n.Tr("tui.all"), searchContent)
			}
			if index, _ := search.kind.GetCurrentOption(); index != 0 {
				t.Fatalf("initial kind option index = %d, want 0 (all)", index)
			}
			search.Close()

			settings := app.ShowSettings()
			settingsScreen := newDrawnSimulation(t, app, size.width, size.height)
			requireInitialDropDownValues(t, "settings", settings.Form, simulationText(settingsScreen, size.width, size.height))
			settings.Close()

			taskForm := app.ShowCreate(domain.KindTask, task.ParentID)
			taskScreen := newDrawnSimulation(t, app, size.width, size.height)
			requireInitialDropDownValues(t, "entity-form-task", taskForm.Form.focusedForm, simulationText(taskScreen, size.width, size.height))
			taskForm.cancel()

			epicForm := app.ShowCreate(domain.KindEpic, "")
			epicScreen := newDrawnSimulation(t, app, size.width, size.height)
			requireInitialDropDownValues(t, "entity-form-epic", epicForm.Form.focusedForm, simulationText(epicScreen, size.width, size.height))
			_, parentText := epicForm.parent.GetCurrentOption()
			if strings.TrimSpace(parentText) == "" {
				t.Fatalf("epic parent option text empty")
			}
			if content := simulationText(epicScreen, size.width, size.height); !strings.Contains(content, strings.TrimSpace(parentText)) {
				t.Fatalf("epic parent none option %q not rendered on first screen:\n%s", parentText, content)
			}
			epicForm.cancel()

			epic, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Dropdown audit epic"})
			if err != nil {
				t.Fatal(err)
			}
			assignment := app.ShowEpicGroupAssignment(epic.ID)
			groupScreen := newDrawnSimulation(t, app, size.width, size.height)
			requireInitialDropDownValues(t, "group-assignment", assignment.Form, simulationText(groupScreen, size.width, size.height))
			assignment.cancel()

			sources := app.ShowLogicSources()
			logicForm := sources.ShowCreateForm()
			logicScreen := newDrawnSimulation(t, app, size.width, size.height)
			requireInitialDropDownValues(t, "logic-create", logicForm.Form, simulationText(logicScreen, size.width, size.height))
			logicForm.cancel()

			scenario, err := app.ShowScenarioCreate()
			if err != nil {
				t.Fatal(err)
			}
			fixture := app.newFixtureForm(scenario)
			fixtureScreen := drawStandaloneForm(t, fixture.Form, size.width, size.height)
			requireInitialDropDownValues(t, "fixture-form", fixture.Form, simulationText(fixtureScreen, size.width, size.height))

			criteria := app.newCriteriaForm(scenario)
			criteriaScreen := drawStandaloneForm(t, criteria.Form, size.width, size.height)
			requireInitialDropDownValues(t, "criteria-form", criteria.Form, simulationText(criteriaScreen, size.width, size.height))
		})
	}
}
