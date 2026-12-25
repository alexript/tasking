package tui

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/gdamore/tcell/v2"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rivo/tview"
)

type regressionMCPPlan struct {
	ID      domain.RegressionPlanID `json:"id"`
	Title   string                  `json:"title"`
	Version storage.Version         `json:"version"`
}

type regressionMCPRun struct {
	ID            domain.RegressionRunID        `json:"id"`
	PlanDigest    string                        `json:"plan_digest"`
	Results       []domain.RegressionCaseResult `json:"results"`
	Counts        service.RegressionRunCounts   `json:"counts"`
	OverallStatus domain.RegressionRunStatus    `json:"overall_status"`
}

type regressionMCPGetOutput struct {
	Plan regressionMCPPlan  `json:"plan"`
	Runs []regressionMCPRun `json:"runs"`
}

func TestRegressionRunReloadMatchesMCPAndHistory(t *testing.T) {
	app, plan := newRegressionRunTestApp(t)
	run := openRegressionRun(t, app)
	run.setStatus(domain.RunStatusPass)
	run.next()
	run.setStatus(domain.RunStatusBlocked)
	run.note.SetText("environment unavailable")
	run.next()
	if event := run.summaryScreen.Layout.GetInputCapture()(tcell.NewEventKey(tcell.KeyCtrlS, 's', tcell.ModNone)); event != nil {
		t.Fatal("Ctrl+S was not consumed by the summary")
	}
	if err := app.Service.Reload(); err != nil {
		t.Fatal(err)
	}
	app.activeRegressions.Refresh()
	app.refreshRegressionViewer(plan.ID)

	storedPlan, err := app.Service.GetRegressionPlan(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	storedVersion, err := app.Service.RegressionPlanVersion(plan.ID)
	if err != nil {
		t.Fatal(err)
	}
	storedRuns := app.Service.ListRegressionRuns(plan.ID)
	if len(storedRuns) != 1 {
		t.Fatalf("stored runs = %#v", storedRuns)
	}

	session := connectRegressionMCP(t, app.Service.Root())
	var fetched regressionMCPGetOutput
	callRegressionMCP(t, session, "tasking_regression_plan_get", map[string]any{"id": string(plan.ID), "include_runs": true}, &fetched)
	if fetched.Plan.ID != storedPlan.ID || fetched.Plan.Title != storedPlan.Title || fetched.Plan.Version != storedVersion || len(fetched.Runs) != 1 {
		t.Fatalf("MCP plan = %#v", fetched)
	}
	if fetched.Runs[0].ID != storedRuns[0].ID || fetched.Runs[0].PlanDigest != storedRuns[0].PlanDigest || !reflect.DeepEqual(fetched.Runs[0].Results, storedRuns[0].Results) {
		t.Fatalf("MCP run = %#v, stored = %#v", fetched.Runs[0], storedRuns[0])
	}
	if fetched.Runs[0].Counts != (service.RegressionRunCounts{Pass: 1, Blocked: 1, Skipped: 1}) || fetched.Runs[0].OverallStatus != domain.RunStatusBlocked {
		t.Fatalf("MCP run counts = %#v", fetched.Runs[0])
	}

	history := openRegressionHistory(t, app)
	if history.Table.GetCell(1, 1).Text != regressionStatusLabel(domain.RunStatusBlocked) || history.Table.GetCell(1, 4).Text != "1" {
		t.Fatalf("history row after reload = %#v", history.Table.GetCell(1, 1))
	}
	simulation := tcell.NewSimulationScreen("UTF-8")
	if err := simulation.Init(); err != nil {
		t.Fatal(err)
	}
	defer simulation.Fini()
	content := drawRegressionAt(app, simulation, 120, 40)
	if !strings.Contains(content, strings.TrimSpace(l10n.Tr("tui.regression_history"))) {
		t.Fatalf("wide history = %s", content)
	}
	x, y, _, _ := history.Table.GetInnerRect()
	consumed, _ := history.Table.MouseHandler()(tview.MouseLeftClick,
		tcell.NewEventMouse(x+1, y+1, tcell.Button1, tcell.ModNone),
		func(primitive tview.Primitive) { app.Application.SetFocus(primitive) })
	if !consumed || app.mode != "regression-run-detail" {
		t.Fatalf("history mouse click consumed = %v, mode = %s", consumed, app.mode)
	}
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		content = drawRegressionAt(app, simulation, size.width, size.height)
		for _, wanted := range []string{string(storedRuns[0].ID), "Wrong password", "environment unavailable"} {
			if !strings.Contains(content, wanted) {
				t.Fatalf("run detail at %dx%d misses %q:\n%s", size.width, size.height, wanted, content)
			}
		}
	}
}

func connectRegressionMCP(t *testing.T, root string) *mcp.ClientSession {
	t.Helper()
	moduleRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	name := "tasking"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binary := filepath.Join(t.TempDir(), name)
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = moduleRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	client := mcp.NewClient(&mcp.Implementation{Name: "regression-tui-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: exec.CommandContext(ctx, binary, "--root", root, "mcp")}, nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = session.Close()
		cancel()
	})
	return session
}

func callRegressionMCP(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any, output any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("MCP tool %s returned %#v", name, result.Content)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, output); err != nil {
		t.Fatal(err)
	}
}
