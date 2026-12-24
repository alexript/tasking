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

func drawRegressionAt(app *App, simulation tcell.SimulationScreen, width, height int) string {
	simulation.SetSize(width, height)
	app.Layout().SetRect(0, 0, width, height)
	app.Layout().Draw(simulation)
	simulation.Show()
	return simulationText(simulation, width, height)
}

// regressionHeaderLine returns the browser table header row of a rendered
// screen, which scopes column assertions away from preview content.
func regressionHeaderLine(content, titleHeader string) string {
	for _, line := range strings.Split(content, "\n") {
		if strings.Contains(line, titleHeader) {
			return line
		}
	}
	return ""
}

func newRegressionScrollApp(t *testing.T) (*App, *domain.RegressionPlan) {
	t.Helper()
	app, task := newTestApp(t)
	title := "登竜門" + strings.Repeat("·登竜門", 11)
	token := "https://example.invalid/" + strings.Repeat("segment/", 12)
	paragraph := "Описание плана с очень длинными строками для проверки прокрутки и переноса"
	longBody := strings.Repeat(token+"\n\n"+paragraph+"\n\n", 6)
	steps := make([]string, 0, 31)
	for index := range 30 {
		steps = append(steps, fmt.Sprintf("Шаг %d: выполнить длинное описание шага номер %d полностью", index+1, index+1))
	}
	steps = append(steps, token)
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID:    task.ID,
		Title:       title,
		Description: longBody,
		Cases: []domain.RegressionCase{
			{Title: title, Steps: steps, Expected: "Длинное ожидание: после отправки формы пользователь возвращается на дашборд", Enabled: true},
			{Title: "Short case", Steps: []string{"Open", "Submit"}, Expected: "Ok", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for index := range 25 {
		if _, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
			EntityID: task.ID, Title: fmt.Sprintf("Plan %02d", index),
		}); err != nil {
			t.Fatal(err)
		}
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if app.activeRegressions == nil {
		t.Fatal("g did not open the regression browser")
	}
	return app, plan
}

func TestRegressionBrowserScrollsAndResizes(t *testing.T) {
	app, _ := newRegressionScrollApp(t)
	screen := app.activeRegressions
	titleHeader := strings.TrimSpace(l10n.Tr("tui.title"))
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()

	content := drawRegressionAt(app, simulation, 120, 40)
	header := regressionHeaderLine(content, titleHeader)
	for _, column := range []string{
		strings.TrimSpace(l10n.Tr("tui.regression_cases")),
		strings.TrimSpace(l10n.Tr("tui.regression_outcome")),
		strings.TrimSpace(l10n.Tr("tui.regression_updated")),
	} {
		if !strings.Contains(header, column) {
			t.Fatalf("wide browser header %q misses %q:\n%s", header, column, content)
		}
	}

	screen.Table.InputHandler()(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModNone), nil)
	content = drawRegressionAt(app, simulation, 120, 40)
	if preview := screen.Preview.GetText(true); !strings.Contains(preview, "Plan 24") {
		t.Fatalf("End did not reach the last plan: %q", preview)
	}
	if !strings.Contains(content, "Plan 24") {
		t.Fatalf("table did not scroll down to the last plan:\n%s", content)
	}

	content = drawRegressionAt(app, simulation, 80, 24)
	if !strings.Contains(content, "Plan 24") {
		t.Fatalf("small layout lost the last plan after resize:\n%s", content)
	}
	screen.Table.InputHandler()(tcell.NewEventKey(tcell.KeyHome, 0, tcell.ModNone), nil)

	content = drawRegressionAt(app, simulation, 80, 24)
	header = regressionHeaderLine(content, titleHeader)
	if !strings.Contains(header, strings.TrimSpace(l10n.Tr("tui.regression_outcome"))) {
		t.Fatalf("narrow browser header %q hides existing columns:\n%s", header, content)
	}
	if strings.Contains(header, strings.TrimSpace(l10n.Tr("tui.regression_updated"))) {
		t.Fatalf("narrow browser header %q shows every column before navigation", header)
	}
	for range 3 {
		screen.Table.InputHandler()(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), nil)
	}
	content = drawRegressionAt(app, simulation, 80, 24)
	header = regressionHeaderLine(content, titleHeader)
	if !strings.Contains(header, strings.TrimSpace(l10n.Tr("tui.regression_updated"))) {
		t.Fatalf("horizontal navigation did not reveal the updated column: %q\n%s", header, content)
	}
	for range 3 {
		screen.Table.InputHandler()(tcell.NewEventKey(tcell.KeyLeft, 0, tcell.ModNone), nil)
	}
	header = regressionHeaderLine(drawRegressionAt(app, simulation, 80, 24), titleHeader)
	if strings.Contains(header, strings.TrimSpace(l10n.Tr("tui.regression_updated"))) {
		t.Fatalf("left navigation did not return the title column: %q", header)
	}

	if screen.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)) != nil {
		t.Fatal("Tab was not consumed by the browser layout")
	}
	if focus := app.Application.GetFocus(); focus != screen.Preview.TextView {
		t.Fatalf("Tab did not focus the preview: %T", focus)
	}
	screen.Preview.TextView.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), nil)
	screen.Preview.TextView.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), nil)
	if row, _ := screen.Preview.TextView.GetScrollOffset(); row <= 0 {
		t.Fatalf("preview did not scroll down: row %d", row)
	}
	screen.Preview.TextView.InputHandler()(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), nil)
	if _, column := screen.Preview.TextView.GetScrollOffset(); column <= 0 {
		t.Fatalf("preview did not scroll horizontally: column %d", column)
	}
	if row, _ := screen.Preview.TextView.GetScrollOffset(); row <= 0 {
		t.Fatalf("horizontal scroll reset the preview position: row %d", row)
	}

	content = drawRegressionAt(app, simulation, 120, 40)
	content = drawRegressionAt(app, simulation, 80, 24)
	if row, _ := screen.Preview.TextView.GetScrollOffset(); row <= 0 {
		t.Fatalf("resize lost the preview scroll position: row %d", row)
	}
	if screen.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)) != nil {
		t.Fatal("Tab was not consumed by the browser layout on the way back")
	}
	if focus := app.Application.GetFocus(); focus != screen.Table {
		t.Fatalf("Tab did not return focus to the table: %T", focus)
	}
	screen.Close()
}

func TestRegressionViewerScrollsAndResizes(t *testing.T) {
	app, _ := newRegressionScrollApp(t)
	screen := app.activeRegressions
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	if screen.OpenPlan(1) == nil {
		t.Fatal("plan viewer did not open")
	}

	content := drawRegressionAt(app, simulation, 80, 24)
	if !strings.Contains(content, "edit · r run") {
		t.Fatalf("viewer hint is not rendered horizontally:\n%s", content)
	}
	view := screen.viewer.TextView
	view.InputHandler()(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), nil)
	if _, column := view.GetScrollOffset(); column <= 0 {
		t.Fatalf("viewer did not scroll horizontally: column %d", column)
	}
	for range 5 {
		view.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), nil)
	}
	if row, _ := view.GetScrollOffset(); row <= 0 {
		t.Fatalf("viewer did not scroll down: row %d", row)
	}
	drawRegressionAt(app, simulation, 120, 40)
	drawRegressionAt(app, simulation, 80, 24)
	if row, _ := view.GetScrollOffset(); row <= 0 {
		t.Fatalf("resize lost the viewer scroll position: row %d", row)
	}
	app.closeRegressionPlan()
	if app.activeRegression != nil {
		t.Fatal("plan viewer did not close")
	}
	screen.Close()
}

func TestRegressionRunScreenScrollsAndFocusCycle(t *testing.T) {
	app, plan := newRegressionScrollApp(t)
	screen := app.activeRegressions
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	if screen.OpenPlan(1) == nil {
		t.Fatal("plan viewer did not open")
	}
	if capture := screen.viewer.TextView.GetInputCapture(); capture(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone)) != nil {
		t.Fatal("r was not consumed by the viewer")
	}
	run := app.activeRegressionRun
	if run == nil {
		t.Fatal("r did not open the run screen")
	}
	drawRegressionAt(app, simulation, 80, 24)
	capture := run.Layout.GetInputCapture()

	for _, want := range []tview.Primitive{run.note, run.Details.TextView, run.Cases, run.note} {
		if capture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone)) != nil {
			t.Fatal("Tab was not consumed by the run layout")
		}
		if focus := app.Application.GetFocus(); focus != want {
			t.Fatalf("run focus cycle: want %T, got %T", want, focus)
		}
	}

	capture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	if focus := app.Application.GetFocus(); focus != run.Details.TextView {
		t.Fatalf("details is unreachable: %T", focus)
	}
	capture(tcell.NewEventKey(tcell.KeyRune, 'f', tcell.ModNone))
	if got := run.results[plan.Cases[0].ID].Status; got != domain.RunStatusNotRun {
		t.Fatalf("status rune changed the result while details are focused: %s", got)
	}
	run.Details.TextView.InputHandler()(tcell.NewEventKey(tcell.KeyPgDn, 0, tcell.ModNone), nil)
	if row, _ := run.Details.TextView.GetScrollOffset(); row <= 0 {
		t.Fatalf("details did not scroll down: row %d", row)
	}
	run.Details.TextView.InputHandler()(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone), nil)
	run.Details.TextView.InputHandler()(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), nil)
	if _, column := run.Details.TextView.GetScrollOffset(); column <= 0 {
		t.Fatalf("details did not scroll horizontally: column %d", column)
	}

	content := drawRegressionAt(app, simulation, 80, 24)
	if !strings.Contains(content, "Short case") || !strings.Contains(content, "13. Шаг 13") {
		t.Fatalf("small run layout misses case content:\n%s", content)
	}
	capture(tcell.NewEventKey(tcell.KeyTab, 0, tcell.ModNone))
	if focus := app.Application.GetFocus(); focus != run.Cases {
		t.Fatalf("run focus cycle: want cases, got %T", focus)
	}
	capture(tcell.NewEventKey(tcell.KeyRune, 'f', tcell.ModNone))
	if got := run.results[plan.Cases[0].ID].Status; got != domain.RunStatusFail {
		t.Fatalf("status rune from the cases table did not apply: %s", got)
	}
	if cell := run.Cases.GetCell(0, 1); cell.MaxWidth != regressionTitleMaxWidth {
		t.Fatalf("case title cell is not width-capped: %d", cell.MaxWidth)
	}
	run.Details.TextView.InputHandler()(tcell.NewEventKey(tcell.KeyHome, 0, tcell.ModNone), nil)
	content = drawRegressionAt(app, simulation, 120, 40)
	if !strings.Contains(content, "Steps") || !strings.Contains(content, "Tab note") || !strings.Contains(content, "details") {
		t.Fatalf("wide run layout misses the case header or footer hint:\n%s", content)
	}
	drawRegressionAt(app, simulation, 80, 24)
	run.finishClose(true)
	if app.activeRegressionRun != nil {
		t.Fatal("confirmed close kept the run screen")
	}
	screen.Close()
}
