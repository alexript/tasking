package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
)

func TestScrollableTextAreasAcrossForms(t *testing.T) {
	tests := []struct {
		name string
		open func(*testing.T, *App, domain.ID) *scrollableTextArea
	}{
		{"settings agents", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea { return app.ShowSettings().Agents }},
		{"settings keys", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea { return app.ShowSettings().Keys }},
		{"settings git templates", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea { return app.ShowSettings().GitTemplates }},
		{"agent args", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea {
			return app.ShowSettings().showAgentEditor("", acpclient.AgentConfig{}).args
		}},
		{"agent env", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea {
			return app.ShowSettings().showAgentEditor("", acpclient.AgentConfig{}).env
		}},
		{"scenario goal", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea {
			form, err := app.ShowScenarioCreate()
			if err != nil {
				t.Fatal(err)
			}
			return form.goal
		}},
		{"persona description", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea {
			form, err := app.ShowPersonaCreate()
			if err != nil {
				t.Fatal(err)
			}
			return form.description
		}},
		{"persona experience", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea {
			form, err := app.ShowPersonaCreate()
			if err != nil {
				t.Fatal(err)
			}
			return form.experience
		}},
		{"persona goal", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea {
			form, err := app.ShowPersonaCreate()
			if err != nil {
				t.Fatal(err)
			}
			return form.goalInput
		}},
		{"regression description", func(t *testing.T, app *App, taskID domain.ID) *scrollableTextArea {
			return app.ShowRegressionPlanCreate(taskID).description
		}},
		{"case preconditions", func(t *testing.T, app *App, taskID domain.ID) *scrollableTextArea {
			return openScrollableRegressionCase(app, taskID).preconditions
		}},
		{"case steps", func(t *testing.T, app *App, taskID domain.ID) *scrollableTextArea {
			return openScrollableRegressionCase(app, taskID).steps
		}},
		{"case expected", func(t *testing.T, app *App, taskID domain.ID) *scrollableTextArea {
			return openScrollableRegressionCase(app, taskID).expected
		}},
		{"criterion description", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea {
			_, form := openCriteriaEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)
			return form.description
		}},
		{"fixture description", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea {
			_, form := openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)
			return form.description
		}},
		{"resource editor", func(t *testing.T, app *App, _ domain.ID) *scrollableTextArea {
			form, err := app.ShowResourceCreate(ux.ResourceSkill)
			if err != nil {
				t.Fatal(err)
			}
			return form.Editor
		}},
	}
	for _, test := range tests {
		for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
			t.Run(fmt.Sprintf("%s/%dx%d", test.name, size.width, size.height), func(t *testing.T) {
				app, task := newTestApp(t)
				area := test.open(t, app, task.ID)
				text := "FIRST\n" + strings.Repeat("long line with wrapped words\n", 100) + "LAST"
				area.SetText(text, false)
				app.Application.SetFocus(area)
				newDrawnSimulation(t, app, size.width, size.height)
				fromRow, fromColumn, toRow, toColumn := area.GetCursor()
				if fromRow != 0 || fromColumn != 0 || toRow != 0 || toColumn != 0 {
					t.Fatalf("initial cursor = %d/%d/%d/%d", fromRow, fromColumn, toRow, toColumn)
				}
				if offset, _ := area.GetOffset(); offset != 0 {
					t.Fatalf("initial offset = %d", offset)
				}
				if _, _, width, _ := area.textViewport(); width <= 0 {
					if _, _, visible := area.verticalScrollbar(); visible {
						t.Fatal("zero-width text area has a scrollbar")
					}
					return
				}
				if _, _, visible := area.verticalScrollbar(); !visible {
					t.Fatal("long text has no scrollbar")
				}
				control := formItemUXControl("test.textarea", "input", area)
				if control.value() != text {
					t.Fatalf("UX value length = %d, want %d", len(control.value()), len(text))
				}
				for range 10 {
					pressKey(t, area, tcell.KeyPgDn, 0)
				}
				newDrawnSimulation(t, app, size.width, size.height)
				if offset, _ := area.GetOffset(); offset == 0 {
					t.Fatal("PgDn did not scroll the text area")
				}
			})
		}
	}
}

func openScrollableRegressionCase(app *App, taskID domain.ID) *RegressionCaseForm {
	plan := app.newRegressionPlanForm(true)
	plan.entityID = taskID
	plan.cases = []domain.RegressionCase{{Title: "Case", Steps: []string{"Step"}, Expected: "Expected", Enabled: true}}
	editor := app.newRegressionCaseForm(plan, 0)
	editor.show()
	return editor
}
