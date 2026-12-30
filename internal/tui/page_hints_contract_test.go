package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/acpclient"
	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/logic"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/state"
	"github.com/alexript/tasking/internal/storage"
	"github.com/alexript/tasking/internal/ux"
	acp "github.com/coder/acp-go-sdk"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type nonTransientHintCase struct {
	pattern   string
	escTo     string
	want      []string
	absent    []string
	absentKey []string
	open      func(t *testing.T, app *App, taskID domain.ID)
	verify    func(t *testing.T, app *App)
}

func hintParts(hints string) []string {
	if strings.TrimSpace(hints) == "" {
		return nil
	}
	return strings.Split(hints, " · ")
}

func hasHintPart(hints, part string) bool {
	for _, candidate := range hintParts(hints) {
		if candidate == part {
			return true
		}
	}
	return false
}

// routeKey mirrors the tview Application key loop: global InputCapture
// (App.handleKey) first, then the root primitive InputHandler routing by
// HasFocus() through Pages/Flex/Form captures down to the focused widget.
func routeKey(app *App, key tcell.Key, ch rune, mod tcell.ModMask) {
	next := app.handleKey(tcell.NewEventKey(key, ch, mod))
	if next == nil {
		return
	}
	root := app.rootLayout
	if root == nil {
		return
	}
	root.InputHandler()(next, func(p tview.Primitive) { app.Application.SetFocus(p) })
}

func routeRune(app *App, ch rune) {
	routeKey(app, tcell.KeyRune, ch, tcell.ModNone)
}

func assertModeAndFront(t *testing.T, app *App, want string) {
	t.Helper()
	if app.frontPage() != want || app.mode != want {
		t.Fatalf("front/mode = %q/%q, want %q", app.frontPage(), app.mode, want)
	}
	if header := app.Header.GetText(true); !strings.Contains(header, l10n.Tr(modeKey(want))) {
		t.Fatalf("header %q does not contain localized mode label %q", header, l10n.Tr(modeKey(want)))
	}
}

// verifyFormTab checks that the advertised Tab binding actually moves the
// focused form item/button on the front page.
func verifyFormTab(t *testing.T, app *App) {
	t.Helper()
	_, front := app.Pages.GetFrontPage()
	form, ok := front.(interface{ GetFocusedItemIndex() (int, int) })
	if !ok {
		t.Fatalf("front page %q (%T) is not a form", app.frontPage(), front)
	}
	beforeItem, beforeButton := form.GetFocusedItemIndex()
	routeKey(app, tcell.KeyTab, 0, tcell.ModNone)
	afterItem, afterButton := form.GetFocusedItemIndex()
	if beforeItem == afterItem && beforeButton == afterButton {
		t.Fatalf("Tab did not change focused form item/button on %q (still %d/%d)", app.frontPage(), afterItem, afterButton)
	}
}

func seedLogicPersonalFile(t *testing.T, app *App, name, content string) {
	t.Helper()
	personalDir := filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic")
	writeTUILogicFile(t, personalDir, name, content)
}

func seedContractRegressionPlan(t *testing.T, app *App, taskID domain.ID) *domain.RegressionPlan {
	t.Helper()
	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: taskID, Title: "Login regression", Description: "End to end login checks",
		Cases: []domain.RegressionCase{
			{Title: "Valid login", Steps: []string{"Open login", "Submit"}, Expected: "Dashboard opens", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func agentEditorContractCase() nonTransientHintCase {
	var editor *AgentEditorScreen
	return nonTransientHintCase{
		pattern: "agent-editor", escTo: "settings",
		want: []string{"Tab/Backtab switch focus", "Enter activate", "Esc cancel"},
		open: func(t *testing.T, app *App, _ domain.ID) {
			editor = app.ShowSettings().showAgentEditor("", acpclient.AgentConfig{})
		},
		verify: func(t *testing.T, app *App) {
			beforeItem, beforeButton := editor.Form.GetFocusedItemIndex()
			routeKey(app, tcell.KeyTab, 0, tcell.ModNone)
			afterItem, afterButton := editor.Form.GetFocusedItemIndex()
			if beforeItem == afterItem && beforeButton == afterButton {
				t.Fatalf("Tab on agent-editor did not move form focus (still %d/%d)", afterItem, afterButton)
			}
		},
	}
}

func contractPageOpeners() []nonTransientHintCase {
	formWant := []string{"Tab/Backtab switch focus", "Enter activate", "Esc cancel"}
	return []nonTransientHintCase{
		{
			pattern: "main", escTo: "",
			want:   []string{"q quit", "? help", "Insert create"},
			absent: []string{"Tab/Backtab switch focus"},
			open:   func(t *testing.T, app *App, _ domain.ID) {},
			verify: func(t *testing.T, app *App) {
				routeRune(app, '?')
				assertModeAndFront(t, app, "help")
				routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
				assertModeAndFront(t, app, "main")
				routeRune(app, '/')
				assertModeAndFront(t, app, "search")
			},
		},
		{
			pattern: "agent", escTo: "main",
			want: []string{"Enter send", "Ctrl-X cancel", "Ctrl-R reconnect", "Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				var ui sync.Mutex
				app.queueUpdate = func(update func()) { ui.Lock(); defer ui.Unlock(); update() }
				fake := &fakeAgentSession{updates: make(chan acp.SessionNotification, 16), cancelled: make(chan struct{})}
				screen := app.showAgentStart(func(context.Context) (promptSession, <-chan acp.SessionNotification, func() error, error) {
					return fake, fake.updates, func() error { return nil }, nil
				})
				<-screen.ready
				t.Cleanup(func() { screen.Close() })
			},
			verify: func(t *testing.T, app *App) {
				app.Application.SetFocus(app.activeAgent.Prompt)
				routeRune(app, 'q')
				if app.activeAgent.Prompt.GetText() != "q" || app.frontPage() != "agent" {
					t.Fatalf("typing q on agent prompt = %q, front %q", app.activeAgent.Prompt.GetText(), app.frontPage())
				}
			},
		},
		{
			pattern: "agent-selection", escTo: "main",
			want: []string{"Enter open", "Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				app.Config.Values["agents"] = map[string]any{
					"alpha": map[string]any{"command": "true"},
					"beta":  map[string]any{"command": "true"},
				}
				app.chooseAgent(func(cfg acpclient.AgentConfig) *AgentScreen {
					app.Config.Values["__contractOpenedAgent"] = cfg.Name
					return nil
				})
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				if app.Config.Values["__contractOpenedAgent"] != "alpha" {
					t.Fatalf("Enter on agent selection opened = %v, want alpha", app.Config.Values["__contractOpenedAgent"])
				}
			},
		},
		{
			pattern: "blocked-work", escTo: "main",
			want: []string{"Up/Down scroll", "Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				app.showBlockedWork(service.PickWorkResult{})
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyDown, 0, tcell.ModNone)
				routeKey(app, tcell.KeyUp, 0, tcell.ModNone)
				assertModeAndFront(t, app, "blocked-work")
			},
		},
		{
			pattern: "criteria-form", escTo: "scenario-form",
			want: []string{"Tab/Backtab switch focus", "n add", "Delete delete", "Ctrl-D Duplicate"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				openCriteriaEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", criteriaScenario)
			},
			verify: func(t *testing.T, app *App) {
				form := app.activeCriteriaForm
				form.description.SetText("existing criterion text", false)
				app.Application.SetFocus(form.List)
				routeRune(app, 'n')
				if form.description.GetText() != "" || app.Application.GetFocus() == form.List {
					t.Fatalf("n on criteria list did not prepare new criterion form: desc=%q focus=%T", form.description.GetText(), app.Application.GetFocus())
				}
			},
		},
		{
			pattern: "dependencies", escTo: "main",
			want:   []string{"Tab switch focus", "Enter select", "Esc close"},
			absent: []string{"a add", "r remove"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				entity, err := app.Service.Get(taskID)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Candidate sibling", ParentID: entity.ParentID}); err != nil {
					t.Fatal(err)
				}
				app.ShowDependencies(taskID)
			},
			verify: func(t *testing.T, app *App) {
				editor := app.activeDependencies
				app.Application.SetFocus(editor.Candidates)
				if hints := app.Actions.HintsFor(app.frontPage()); !hasHintPart(hints, "a add") || hasHintPart(hints, "r remove") {
					t.Fatalf("candidates focus hints must show a add without r remove: %q", hints)
				}
				siblingIndex := -1
				for index, match := range editor.matches {
					if match.Entity.Title == "Candidate sibling" {
						siblingIndex = index
						break
					}
				}
				if siblingIndex < 0 {
					t.Fatal("seeded sibling candidate not found in editor.matches")
				}
				editor.Candidates.SetCurrentItem(siblingIndex)
				before := editor.Current.GetItemCount()
				routeRune(app, 'a')
				if editor.Current.GetItemCount() != before+1 {
					t.Fatalf("a add did not add dependency: current count %d, want %d", editor.Current.GetItemCount(), before+1)
				}
				app.Application.SetFocus(editor.Current)
				if hints := app.Actions.HintsFor(app.frontPage()); !hasHintPart(hints, "r remove") || hasHintPart(hints, "a add") {
					t.Fatalf("current list focus hints must show r remove without a add: %q", hints)
				}
				routeRune(app, 'r')
				if editor.Current.GetItemCount() != before {
					t.Fatalf("r remove did not remove dependency: current count %d, want %d", editor.Current.GetItemCount(), before)
				}
				app.Application.SetFocus(editor.Search)
				if hasHintPart(app.Actions.HintsFor(app.frontPage()), "a add") {
					t.Fatal("a add hint shown while filter input focused")
				}
				routeRune(app, 'a')
				if editor.Search.GetText() != "a" {
					t.Fatalf("typing a into focused search input produced %q", editor.Search.GetText())
				}
			},
		},
		{
			pattern: "diagnostics", escTo: "main",
			want: []string{"r reload", "Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowDiagnostics() },
			verify: func(t *testing.T, app *App) {
				routeRune(app, 'r')
				assertModeAndFront(t, app, "diagnostics")
			},
		},
		{
			pattern: "document", escTo: "documents",
			want: []string{"Up/Down/PgUp/PgDn/Home/End scroll", "Esc close"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				lines := make([]string, 200)
				for i := range lines {
					lines[i] = fmt.Sprintf("Line %d with body text", i+1)
				}
				if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: taskID, Title: "Long guide", Content: strings.Join(lines, "\n\n")}); err != nil {
					t.Fatal(err)
				}
				ds := app.ShowDocuments(taskID)
				ds.OpenAt(0)
			},
			verify: func(t *testing.T, app *App) {
				newDrawnSimulation(t, app, 120, 40)
				routeKey(app, tcell.KeyEnd, 0, tcell.ModNone)
				newDrawnSimulation(t, app, 120, 40)
				if row, _ := app.activeDocument.GetScrollOffset(); row == 0 {
					t.Fatal("End did not scroll document content")
				}
				routeKey(app, tcell.KeyHome, 0, tcell.ModNone)
				newDrawnSimulation(t, app, 120, 40)
				if row, _ := app.activeDocument.GetScrollOffset(); row != 0 {
					t.Fatalf("Home did not return document scroll to top: row=%d", row)
				}
			},
		},
		{
			pattern: "documents", escTo: "main",
			want: []string{"Tab preview", "Backtab list", "Enter open", "Esc close"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				if _, err := app.Service.CreateDocument(t.Context(), service.DocumentCreateInput{EntityID: taskID, Title: "Guide", Content: "# Guide\n\nBody"}); err != nil {
					t.Fatal(err)
				}
				app.ShowDocuments(taskID)
			},
			verify: func(t *testing.T, app *App) {
				screen := app.activeDocuments
				routeKey(app, tcell.KeyTab, 0, tcell.ModNone)
				if !screen.Preview.HasFocus() && app.Application.GetFocus() != screen.Preview.TextView {
					t.Fatalf("Tab did not focus document preview: focus=%T", app.Application.GetFocus())
				}
				routeKey(app, tcell.KeyBacktab, 0, tcell.ModNone)
				if !screen.List.HasFocus() {
					t.Fatal("Backtab did not return focus to documents list")
				}
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				assertModeAndFront(t, app, "document")
			},
		},
		{
			pattern: "entity-form", escTo: "main",
			want: formWant,
			open: func(t *testing.T, app *App, taskID domain.ID) { app.ShowCreate(domain.KindSubtask, taskID) },
			verify: func(t *testing.T, app *App) {
				app.Application.SetFocus(app.activeForm.title)
				routeRune(app, 'Z')
				if app.activeForm.title.GetText() == "" {
					t.Fatal("typing into focused entity form field produced no text")
				}
			},
		},
		{
			pattern: "epic-group-form", escTo: "main",
			want: formWant,
			open: func(t *testing.T, app *App, _ domain.ID) {
				epic, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindEpic, Title: "Contract epic"})
				if err != nil {
					t.Fatal(err)
				}
				app.ShowEpicGroupAssignment(epic.ID)
			},
			verify: verifyFormTab,
		},
		{
			pattern: "fixture-form", escTo: "scenario-form",
			want: []string{"Tab/Backtab switch focus", "n add", "Delete delete"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				openFixtureEditor(t, app, ".tasking/ux/scenarios/checkout.yaml", fixtureScenario)
			},
			verify: func(t *testing.T, app *App) {
				form := app.activeFixtureForm
				form.title.SetText("draft fixture title")
				app.Application.SetFocus(form.List)
				routeRune(app, 'n')
				if form.title.GetText() != "" || app.Application.GetFocus() == form.List {
					t.Fatalf("n on fixture list did not prepare new fixture form: title=%q focus=%T", form.title.GetText(), app.Application.GetFocus())
				}
			},
		},
		{
			pattern: "group-form", escTo: "main",
			want: formWant,
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowCreateGroup() },
			verify: func(t *testing.T, app *App) {
				app.Application.SetFocus(app.activeGroupForm.Name)
				routeRune(app, 'G')
				if app.activeGroupForm.Name.GetText() != "G" {
					t.Fatalf("group name field text = %q, want G", app.activeGroupForm.Name.GetText())
				}
			},
		},
		{
			pattern: "group-trash", escTo: "main",
			want: []string{"Enter/r restore", "Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowDeletedGroups() },
			verify: func(t *testing.T, app *App) {
				routeRune(app, 'r')
				assertModeAndFront(t, app, "group-trash")
			},
		},
		{
			pattern: "help", escTo: "main",
			want: []string{"Esc/? close"},
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowHelp() },
			verify: func(t *testing.T, app *App) {
				routeRune(app, '?')
				assertModeAndFront(t, app, "main")
			},
		},
		{
			pattern: "logic", escTo: "main",
			want: []string{"D Delete logic source", "R Rename logic source", "n New logic source", "Enter open", "Ctrl-P Quick open"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedLogicPersonalFile(t, app, "mine.lisp", "(defn mine [] 1)\n")
				app.ShowLogicSources()
			},
			verify: func(t *testing.T, app *App) {
				sources := app.activeLogicSources
				idx := personalLogicEntryIndex(t, sources, "mine.lisp")
				sources.List.SetCurrentItem(idx)
				routeRune(app, 'R')
				assertModeAndFront(t, app, "logic-rename")
				routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
				assertModeAndFront(t, app, "logic")

				sources.List.SetCurrentItem(idx)
				routeRune(app, 'D')
				if app.frontPage() != "logic-delete-confirm" || app.mode != "logic" {
					t.Fatalf("D delete front/mode = %q/%q, want logic-delete-confirm over logic", app.frontPage(), app.mode)
				}
				routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
				assertModeAndFront(t, app, "logic")

				sources.List.SetCurrentItem(idx)
				routeRune(app, 'n')
				assertModeAndFront(t, app, "logic-create")
				routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
				assertModeAndFront(t, app, "logic")

				sources.List.SetCurrentItem(idx)
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				assertModeAndFront(t, app, "logic-editor")
			},
		},
		{
			pattern: "logic-create", escTo: "logic",
			want:   formWant,
			open:   func(t *testing.T, app *App, _ domain.ID) { app.ShowLogicSources().ShowCreateForm() },
			verify: verifyFormTab,
		},
		{
			pattern: "logic-diagnostics", escTo: "main",
			want: []string{"r reload logic", "f filter", "Enter open"},
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowLogicDiagnostics() },
			verify: func(t *testing.T, app *App) {
				screen := app.activeLogicDiagnostics
				before := screen.layer
				routeRune(app, 'f')
				if screen.layer == before {
					t.Fatalf("f filter did not change layer filter: still %v", screen.layer)
				}
			},
		},
		{
			pattern: "logic-diff", escTo: "logic",
			want: []string{"p switch layer pair", "d filter definitions", "n/N next/previous change"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedLogicPersonalFile(t, app, "mine.lisp", "(defn one [] 1)\n(defn two [] 2)\n")
				sources := app.ShowLogicSources()
				if sources.ShowLogicDiff() == nil {
					t.Fatal("ShowLogicDiff returned nil")
				}
			},
			verify: func(t *testing.T, app *App) {
				diff := app.activeLogicDiff
				beforePair := diff.pair
				routeRune(app, 'p')
				if diff.pair == beforePair {
					t.Fatal("p did not switch layer pair in diff")
				}
			},
		},
		{
			pattern: "logic-editor", escTo: "logic",
			want:   []string{"Ctrl-S save logic", "Shift+Ctrl-S save all", "Ctrl-P Quick open", "g go to definition"},
			absent: []string{"c copy file to upper layer"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedLogicPersonalFile(t, app, "mine.lisp", "(defn mine [] 1)\n")
				sources := app.ShowLogicSources()
				sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "mine.lisp"))
			},
			verify: func(t *testing.T, app *App) {
				editor := app.activeLogicEditor
				editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn mine [] 42)\n")
				routeKey(app, tcell.KeyCtrlS, 0, tcell.ModNone)
				if editor.buffer.dirty {
					t.Fatal("Ctrl-S did not clear dirty flag after save")
				}
				data, err := os.ReadFile(filepath.Join(app.Service.Root(), "xdg-user", "tasking", "logic", "mine.lisp"))
				if err != nil || !strings.Contains(string(data), "42") {
					t.Fatalf("saved file content = %q, err=%v", data, err)
				}
				routeKey(app, tcell.KeyCtrlP, 0, tcell.ModNone)
				assertModeAndFront(t, app, "logic-quick-open")
			},
		},
		{
			pattern: "logic-file", escTo: "logic",
			want:   []string{"c copy file to upper layer", "Tab/Backtab switch open file"},
			absent: []string{"Ctrl-S save logic"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				sources := app.ShowLogicSources()
				sources.OpenAt(1)
			},
			verify: func(t *testing.T, app *App) {
				file := service.LogicSourceFile{}
				sources := app.activeLogicSources
				for _, entry := range sources.entries {
					if !entry.header && entry.file.Layer == logic.LayerBuiltin {
						file = entry.file
						break
					}
				}
				sources.OpenAt(sourcesIndexOf(sources, file.Name))
				routeRune(app, 'c')
				if _, err := app.Service.ReadLogicSource(logic.LayerPersonal, file.Name); err != nil {
					t.Fatalf("c copy from built-in viewer did not copy to personal layer: %v", err)
				}
			},
		},
		{
			pattern: "logic-goto", escTo: "logic-editor",
			want: formWant,
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedLogicPersonalFile(t, app, "mine.lisp", "(defn mine [] 1)\n")
				sources := app.ShowLogicSources()
				editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "mine.lisp"))
				editor.ShowGoto()
			},
			verify: func(t *testing.T, app *App) {
				routeRune(app, '1')
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				assertModeAndFront(t, app, "logic-editor")
			},
		},
		{
			pattern: "logic-quick-open", escTo: "logic",
			want: []string{"Esc close", "Enter list"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedLogicPersonalFile(t, app, "mine.lisp", "(defn mine [] 1)\n")
				app.ShowLogicSources().ShowLogicQuickOpen()
			},
			verify: func(t *testing.T, app *App) {
				quick := app.activeLogicQuickOpen
				app.Application.SetFocus(quick.Input)
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				if !quick.List.HasFocus() {
					t.Fatal("Enter from quick-open input did not focus list as advertised")
				}
				if hints := app.Actions.HintsFor(app.frontPage()); !hasHintPart(hints, "Enter "+l10n.Tr("action.open")) {
					t.Fatalf("quick-open list focus hints = %q", hints)
				}
			},
		},
		{
			pattern: "logic-reference", escTo: "main",
			want: []string{"Esc close", "Enter list"},
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowLogicReference() },
			verify: func(t *testing.T, app *App) {
				ref := app.activeLogicReference
				app.Application.SetFocus(ref.Input)
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				if !ref.List.HasFocus() {
					t.Fatal("Enter from reference input did not focus results list")
				}
			},
		},
		{
			pattern: "logic-rename", escTo: "logic",
			want: formWant,
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedLogicPersonalFile(t, app, "mine.lisp", "(defn mine [] 1)\n")
				sources := app.ShowLogicSources()
				sources.List.SetCurrentItem(personalLogicEntryIndex(t, sources, "mine.lisp"))
				sources.ShowRenameForm()
			},
			verify: verifyFormTab,
		},
		{
			pattern: "logic-search", escTo: "logic",
			want: []string{"Ctrl-D Definitions", "Enter list"},
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowLogicSources().ShowLogicSearch() },
			verify: func(t *testing.T, app *App) {
				search := app.activeLogicSearch
				app.Application.SetFocus(search.Input)
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				if !search.List.HasFocus() {
					t.Fatal("Enter from search input did not focus results list")
				}
			},
		},
	}
}

func contractPageOpenersRest() []nonTransientHintCase {
	formWant := []string{"Tab/Backtab switch focus", "Enter activate", "Esc cancel"}
	return []nonTransientHintCase{
		{
			pattern: "persona-form", escTo: "main",
			want:   []string{"Tab/Backtab switch focus", "Ctrl-P preview", "Ctrl-D Duplicate"},
			absent: []string{"n add"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				if _, err := app.ShowPersonaCreate(); err != nil {
					t.Fatal(err)
				}
			},
			verify: func(t *testing.T, app *App) {
				form := app.activePersonaForm
				routeKey(app, tcell.KeyCtrlP, 0, tcell.ModNone)
				assertModeAndFront(t, app, "persona-preview")
				routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
				assertModeAndFront(t, app, "persona-form")
				app.Application.SetFocus(form.goalsList)
				if hints := app.Actions.HintsFor(app.frontPage()); !hasHintPart(hints, "n add") || !hasHintPart(hints, "Delete delete") {
					t.Fatalf("persona goals focus hints = %q", hints)
				}
				routeRune(app, 'n')
				if !form.goalInput.HasFocus() {
					t.Fatal("n on goals list did not focus new-goal input")
				}
			},
		},
		{
			pattern: "persona-preview", escTo: "persona-form",
			want: []string{"Esc/Ctrl-P close"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				form, err := app.ShowPersonaCreate()
				if err != nil {
					t.Fatal(err)
				}
				form.showPreview()
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyCtrlP, 0, tcell.ModNone)
				assertModeAndFront(t, app, "persona-form")
			},
		},
		{
			pattern: "persona-smoke", escTo: "persona-form",
			want: []string{"Enter/Esc finish"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				form, err := app.ShowPersonaCreate()
				if err != nil {
					t.Fatal(err)
				}
				form.smoke = &personaSmokeState{sessionID: "smoke-1", width: 120, height: 40, finished: true}
				form.showSmokeScreen(ux.Session{ID: "smoke-1", PersonaID: "p1", Scenario: ux.Scenario{ID: "s1", Version: 1, Goal: "Goal"}})
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				assertModeAndFront(t, app, "persona-form")
			},
		},
		{
			pattern: "persona-smoke-issues", escTo: "persona-form",
			want: []string{"Enter/Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				form, err := app.ShowPersonaCreate()
				if err != nil {
					t.Fatal(err)
				}
				form.showSmokeIssues([]ux.ResourceIssue{{Field: "goal", Message: "missing"}})
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				assertModeAndFront(t, app, "persona-form")
			},
		},
		{
			pattern: "persona-smoke-pick", escTo: "persona-form",
			want: []string{"Enter open", "s size", "Esc cancel"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				form, err := app.ShowPersonaCreate()
				if err != nil {
					t.Fatal(err)
				}
				form.showSmokePicker([]ux.Scenario{{ID: "s1", Title: "One", Goal: "g1"}, {ID: "s2", Title: "Two", Goal: "g2"}})
			},
			verify: func(t *testing.T, app *App) {
				form := app.activePersonaForm
				routeRune(app, 's')
				if form.smokePick.width != 80 || form.smokePick.height != 24 {
					t.Fatalf("s size after toggle = %dx%d, want 80x24", form.smokePick.width, form.smokePick.height)
				}
				routeRune(app, 's')
				if form.smokePick.width != 120 || form.smokePick.height != 40 {
					t.Fatalf("s size second toggle = %dx%d, want 120x40", form.smokePick.width, form.smokePick.height)
				}
			},
		},
		{
			pattern: "ready", escTo: "main",
			want: []string{"Tab/Backtab switch focus", "Enter open", "Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowReady() },
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyTab, 0, tcell.ModNone)
				if hasHintPart(app.Actions.HintsFor(app.frontPage()), "Enter "+l10n.Tr("action.open")) {
					t.Fatal("ready details focus still advertises list Enter open")
				}
			},
		},
		{
			pattern: "regression-case-form", escTo: "regression-plan-form",
			want:   formWant,
			absent: []string{"? help"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				plan := seedContractRegressionPlan(t, app, taskID)
				form, err := app.ShowRegressionPlanEdit(plan.ID)
				if err != nil {
					t.Fatal(err)
				}
				openRegressionCaseEditor(t, form, 0)
			},
			verify: func(t *testing.T, app *App) {
				form := app.activeRegressionCaseForm
				app.Application.SetFocus(form.title)
				routeRune(app, '?')
				if !strings.Contains(form.title.GetText(), "?") || app.frontPage() != "regression-case-form" {
					t.Fatalf("typing ? into case title = %q, front %q", form.title.GetText(), app.frontPage())
				}
				app.Application.SetFocus(form.Form.GetButton(0))
				if hints := app.Actions.HintsFor(app.frontPage()); !hasHintPart(hints, "? "+l10n.Tr("action.help")) {
					t.Fatalf("case form button focus missing ? help hint: %q", hints)
				}
				routeRune(app, '?')
				assertModeAndFront(t, app, "help")
			},
		},
		{
			pattern: "regression-plan", escTo: "regressions",
			want:   []string{"Delete delete plan", "e edit", "r run", "h history", "? help"},
			absent: []string{"u restore"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				seedContractRegressionPlan(t, app, taskID)
				screen := app.ShowRegressionPlans(taskID)
				if screen.OpenPlan(1) == nil {
					t.Fatal("OpenPlan(1) returned nil")
				}
			},
			verify: func(t *testing.T, app *App) {
				routeRune(app, '?')
				assertModeAndFront(t, app, "help")
				routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
				assertModeAndFront(t, app, "regression-plan")
				routeRune(app, 'h')
				assertModeAndFront(t, app, "regression-run-history")
			},
		},
		{
			pattern: "regression-plan-form", escTo: "main",
			want:   []string{"Ctrl-P preview", "Tab/Backtab switch focus"},
			absent: []string{"? help", "n add case", "Enter edit case", "Ctrl-D duplicate case", "Delete delete case", "Ctrl+Up/Ctrl+Down reorder"},
			open:   func(t *testing.T, app *App, taskID domain.ID) { app.ShowRegressionPlanCreate(taskID) },
			verify: func(t *testing.T, app *App) {
				form := app.activeRegressionPlanForm
				app.Application.SetFocus(form.title)
				routeRune(app, '?')
				if !strings.Contains(form.title.GetText(), "?") || app.frontPage() != "regression-plan-form" {
					t.Fatalf("typing ? into plan title = %q, front %q", form.title.GetText(), app.frontPage())
				}
				app.Application.SetFocus(form.Cases)
				if hints := app.Actions.HintsFor(app.frontPage()); !hasHintPart(hints, "? "+l10n.Tr("action.help")) ||
					!hasHintPart(hints, "n add case") || !hasHintPart(hints, "Enter edit case") {
					t.Fatalf("plan cases focus missing case/help hints: %q", hints)
				}
				before := len(form.cases)
				routeRune(app, 'n')
				if len(form.cases) != before+1 {
					t.Fatalf("n add case count = %d, want %d", len(form.cases), before+1)
				}
				routeKey(app, tcell.KeyCtrlP, 0, tcell.ModNone)
				assertModeAndFront(t, app, "regression-plan-form-preview")
			},
		},
		{
			pattern: "regression-plan-form-preview", escTo: "regression-plan-form",
			want: []string{"Esc/Ctrl-P close"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				plan := seedContractRegressionPlan(t, app, taskID)
				form, err := app.ShowRegressionPlanEdit(plan.ID)
				if err != nil {
					t.Fatal(err)
				}
				form.showPreview()
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyCtrlP, 0, tcell.ModNone)
				assertModeAndFront(t, app, "regression-plan-form")
			},
		},
		{
			pattern: "regression-run", escTo: "main",
			want: []string{"p/f/b/s status", "n next case", "Esc back", "Tab switch focus", "? help"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				plan := seedContractRegressionPlan(t, app, taskID)
				if app.ShowRegressionRun(plan) == nil {
					t.Fatal("ShowRegressionRun returned nil")
				}
			},
			verify: func(t *testing.T, app *App) {
				run := app.activeRegressionRun
				app.Application.SetFocus(run.note)
				if hints := app.Actions.HintsFor(app.frontPage()); hasHintPart(hints, "p/f/b/s status") || hasHintPart(hints, "? "+l10n.Tr("action.help")) {
					t.Fatalf("run note focus leaked status/help hints: %q", hints)
				}
				routeRune(app, 'p')
				if !strings.Contains(run.note.GetText(), "p") {
					t.Fatalf("typing p into run note produced %q", run.note.GetText())
				}
				app.Application.SetFocus(run.Cases)
				before := run.results[run.plan.Cases[0].ID].Status
				routeRune(app, 'p')
				if run.results[run.plan.Cases[0].ID].Status == before {
					t.Fatal("p on cases list did not set pass status")
				}
			},
		},
		{
			pattern: "regression-run-detail", escTo: "regression-run-history",
			want: []string{"? help", "Esc close"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				plan := seedContractRegressionPlan(t, app, taskID)
				screen := app.ShowRegressionPlans(taskID)
				screen.OpenPlan(1)
				app.ShowRegressionRunHistory(plan)
				if app.ShowRegressionRunDetail(plan, &domain.RegressionRun{ID: "RRN-TEST-1", PlanID: plan.ID}) == nil {
					t.Fatal("ShowRegressionRunDetail returned nil")
				}
			},
			verify: func(t *testing.T, app *App) {
				routeRune(app, '?')
				assertModeAndFront(t, app, "help")
			},
		},
		{
			pattern: "regression-run-history", escTo: "regression-plan",
			want: []string{"? help", "Enter open", "Esc close"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				plan := seedContractRegressionPlan(t, app, taskID)
				screen := app.ShowRegressionPlans(taskID)
				screen.OpenPlan(1)
				app.ShowRegressionRunHistory(plan)
			},
			verify: func(t *testing.T, app *App) {
				routeRune(app, '?')
				assertModeAndFront(t, app, "help")
			},
		},
		{
			pattern: "regression-run-summary", escTo: "regression-run",
			want: []string{"Esc back", "Ctrl-S record run"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				plan := seedContractRegressionPlan(t, app, taskID)
				app.ShowRegressionRun(plan).showSummary()
			},
			verify: func(t *testing.T, app *App) {
				planID := app.activeRegressionRun.plan.ID
				before := len(app.Service.ListRegressionRuns(planID))
				routeKey(app, tcell.KeyCtrlS, 0, tcell.ModNone)
				after := len(app.Service.ListRegressionRuns(planID))
				if after <= before {
					t.Fatalf("Ctrl-S record run did not record a run: before=%d after=%d", before, after)
				}
			},
		},
		{
			pattern: "regressions", escTo: "main",
			want: []string{"Insert new plan", "Enter open", "v include deleted", "u restore", "Tab/Backtab switch focus", "? help"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				seedContractRegressionPlan(t, app, taskID)
				app.ShowRegressionPlans(taskID)
			},
			verify: func(t *testing.T, app *App) {
				screen := app.activeRegressions
				before := screen.includeDeleted
				routeRune(app, 'v')
				if screen.includeDeleted == before {
					t.Fatal("v did not toggle include deleted")
				}
				routeKey(app, tcell.KeyInsert, 0, tcell.ModNone)
				assertModeAndFront(t, app, "regression-plan-form")
			},
		},
	}
}

func contractPageOpenersExtra() []nonTransientHintCase {
	return []nonTransientHintCase{
		{
			pattern: "resource", escTo: "main",
			want:      []string{"Ctrl-S save", "Ctrl-P preview", "Ctrl-D Duplicate", "Ctrl-X archive", "Esc close"},
			absentKey: []string{"Tab"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedUXResourceSet(t, app)
				if _, err := app.ShowResourceEditor(".agents/skills/ux-researcher/loop.md"); err != nil {
					t.Fatal(err)
				}
			},
			verify: func(t *testing.T, app *App) {
				editor := app.activeResource
				app.Application.SetFocus(editor.Editor)
				beforeLen := len(editor.Editor.GetText())
				routeKey(app, tcell.KeyTab, 0, tcell.ModNone)
				if len(editor.Editor.GetText()) <= beforeLen {
					t.Fatalf("Tab on resource editor did not insert tab text (before=%d after=%d)", beforeLen, len(editor.Editor.GetText()))
				}
				routeKey(app, tcell.KeyCtrlP, 0, tcell.ModNone)
				assertModeAndFront(t, app, "resource-preview")
			},
		},
		{
			pattern: "resource-conflict", escTo: "resource",
			want: []string{"Ctrl-R reload", "Ctrl-O overwrite", "Esc back"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedUXResourceSet(t, app)
				editor, err := app.ShowResourceEditor(".agents/skills/ux-researcher/loop.md")
				if err != nil {
					t.Fatal(err)
				}
				editor.showConflict(&storage.ResourceConflict{Path: editor.path, Content: []byte("external version body\n")})
			},
			verify: func(t *testing.T, app *App) {
				editor := app.activeResource
				editor.Editor.SetText("unsaved local draft\n", true)
				editor.dirty = true
				routeKey(app, tcell.KeyCtrlR, 0, tcell.ModNone)
				assertModeAndFront(t, app, "resource")
				if editor.dirty || strings.Contains(editor.Editor.GetText(), "unsaved local draft") {
					t.Fatalf("Ctrl-R reload did not reload from disk and clear dirty state: dirty=%v text=%q", editor.dirty, editor.Editor.GetText())
				}
			},
		},
		{
			pattern: "resource-preview", escTo: "resource",
			want: []string{"Esc/Ctrl-P close"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedUXResourceSet(t, app)
				editor, err := app.ShowResourceEditor(".agents/skills/ux-researcher/loop.md")
				if err != nil {
					t.Fatal(err)
				}
				editor.showPreview()
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyCtrlP, 0, tcell.ModNone)
				assertModeAndFront(t, app, "resource")
			},
		},
		{
			pattern: "resource-save", escTo: "resource",
			want: []string{"Ctrl-S/Enter save", "Esc revert changes"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedUXResourceSet(t, app)
				editor, err := app.ShowResourceEditor(".agents/skills/ux-researcher/loop.md")
				if err != nil {
					t.Fatal(err)
				}
				editor.Editor.SetText(editor.Editor.GetText()+"\nextra draft line\n", true)
				editor.showSaveConfirm()
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
				assertModeAndFront(t, app, "resource")
				if strings.Contains(app.activeResource.Editor.GetText(), "extra draft line") {
					t.Fatal("Esc revert on resource-save did not revert unsaved edit")
				}
			},
		},
		{
			pattern: "scenario-form", escTo: "main",
			want: []string{"Tab/Backtab switch focus", "Ctrl-P preview", "Ctrl-F fixture", "Ctrl-K criteria"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				if _, err := app.ShowScenarioCreate(); err != nil {
					t.Fatal(err)
				}
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyCtrlK, 0, tcell.ModNone)
				assertModeAndFront(t, app, "criteria-form")
				routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
				assertModeAndFront(t, app, "scenario-form")
				routeKey(app, tcell.KeyCtrlF, 0, tcell.ModNone)
				assertModeAndFront(t, app, "fixture-form")
			},
		},
		{
			pattern: "scenario-preview", escTo: "scenario-form",
			want: []string{"Esc/Ctrl-P close"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				form, err := app.ShowScenarioCreate()
				if err != nil {
					t.Fatal(err)
				}
				form.showPreview()
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyCtrlP, 0, tcell.ModNone)
				assertModeAndFront(t, app, "scenario-form")
			},
		},
		{
			pattern: "scenario-smoke", escTo: "scenario-form",
			want: []string{"Enter/Esc finish"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				form, err := app.ShowScenarioCreate()
				if err != nil {
					t.Fatal(err)
				}
				form.smoke = &scenarioSmokeState{sessionID: "smoke-1", width: 120, height: 40, finished: true}
				form.showScenarioSmokeScreen(ux.Session{ID: "smoke-1", PersonaID: "p1", Scenario: ux.Scenario{ID: "s1", Version: 1, Goal: "Goal"}})
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				assertModeAndFront(t, app, "scenario-form")
			},
		},
		{
			pattern: "scenario-smoke-issues", escTo: "scenario-form",
			want: []string{"Enter/Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				form, err := app.ShowScenarioCreate()
				if err != nil {
					t.Fatal(err)
				}
				form.showScenarioSmokeIssues([]ux.ResourceIssue{{Field: "goal", Message: "missing"}})
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				assertModeAndFront(t, app, "scenario-form")
			},
		},
		{
			pattern: "scenario-smoke-pick", escTo: "scenario-form",
			want: []string{"Enter open", "s size", "Esc cancel"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				form, err := app.ShowScenarioCreate()
				if err != nil {
					t.Fatal(err)
				}
				form.showScenarioSmokePicker(ux.Scenario{ID: "s1", Version: 1, Goal: "g1"}, []ux.Persona{{ID: "p1", Version: 1, Name: "One"}})
			},
			verify: func(t *testing.T, app *App) {
				form := app.activeScenarioForm
				routeRune(app, 's')
				if form.smokePick.width != 80 || form.smokePick.height != 24 {
					t.Fatalf("scenario s size toggle = %dx%d, want 80x24", form.smokePick.width, form.smokePick.height)
				}
			},
		},
		{
			pattern: "search", escTo: "main",
			want:   []string{"Tab/Backtab switch focus", "Esc close"},
			absent: []string{"Enter open"},
			open:   func(t *testing.T, app *App, _ domain.ID) { app.ShowSearch() },
			verify: func(t *testing.T, app *App) {
				search := app.activeSearch
				app.Application.SetFocus(search.Results)
				if hints := app.Actions.HintsFor(app.frontPage()); !hasHintPart(hints, "Enter "+l10n.Tr("action.open")) {
					t.Fatalf("search results focus hints miss Enter open: %q", hints)
				}
				app.Application.SetFocus(search.Query)
				if hasHintPart(app.Actions.HintsFor(app.frontPage()), "Enter "+l10n.Tr("action.open")) {
					t.Fatal("search query focus still advertises Enter open")
				}
			},
		},
		{
			pattern: "settings", escTo: "main",
			want: []string{"Tab/Backtab switch focus", "Enter activate", "Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowSettings() },
			verify: func(t *testing.T, app *App) {
				settings := app.activeSettings
				before, beforeBtn := settings.Form.GetFocusedItemIndex()
				routeKey(app, tcell.KeyTab, 0, tcell.ModNone)
				after, afterBtn := settings.Form.GetFocusedItemIndex()
				if before == after && beforeBtn == afterBtn {
					t.Fatalf("Tab did not move settings focus (still %d/%d)", after, afterBtn)
				}
			},
		},
		{
			pattern: "trash", escTo: "main",
			want: []string{"Enter/r restore", "Esc close"},
			open: func(t *testing.T, app *App, taskID domain.ID) {
				version, err := app.Service.Version(taskID)
				if err != nil {
					t.Fatal(err)
				}
				if err := app.Service.DeleteWithVersion(t.Context(), taskID, &version); err != nil {
					t.Fatal(err)
				}
				app.ShowTrash()
			},
			verify: func(t *testing.T, app *App) {
				before := app.activeTrash.List.GetItemCount()
				if before == 0 {
					t.Fatal("expected seeded soft-deleted task in trash")
				}
				routeRune(app, 'r')
				if app.activeTrash.List.GetItemCount() != before-1 {
					t.Fatalf("r restore did not reduce trash rows: before=%d after=%d", before, app.activeTrash.List.GetItemCount())
				}
			},
		},
		{
			pattern: "ux-baseline", escTo: "main",
			want: []string{"Esc close", "b next", "u edit", "r replay", "c compare"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				report := seedUXBaselineReport(t, app, "RPT-TEST-HINTS")
				seedUXBaseline(t, app, "test-baseline", report.ID, false)
				if _, err := app.ShowUXBaseline("test-baseline"); err != nil {
					t.Fatal(err)
				}
			},
			verify: func(t *testing.T, app *App) {
				routeRune(app, 'c')
				assertModeAndFront(t, app, "ux-compare")
			},
		},
		{
			pattern: "ux-baseline-save", escTo: "main",
			want:   []string{"Esc close", "Ctrl-S save", "Down switch focus"},
			absent: []string{"Enter select"},
			open:   func(t *testing.T, app *App, _ domain.ID) { app.ShowUXBaselineCreate() },
			verify: func(t *testing.T, app *App) {
				screen := app.activeUXBaselineSave
				routeKey(app, tcell.KeyDown, 0, tcell.ModNone)
				if !screen.List.HasFocus() {
					t.Fatal("Down from baseline-save filter did not focus list")
				}
				if hints := app.Actions.HintsFor(app.frontPage()); !hasHintPart(hints, "Enter "+l10n.Tr("action.select")) {
					t.Fatalf("baseline-save list focus hints = %q", hints)
				}
			},
		},
		{
			pattern: "ux-compare", escTo: "main",
			want: []string{"Esc close", "Down switch focus"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				report := seedUXBaselineReport(t, app, "RPT-TEST-HINTS")
				seedUXBaseline(t, app, "test-baseline", report.ID, false)
				baseline, err := app.Service.LoadUXBaseline("test-baseline")
				if err != nil {
					t.Fatal(err)
				}
				app.ShowUXCompare(baseline)
			},
			verify: func(t *testing.T, app *App) {
				screen := app.activeUXCompare
				if screen.Filter != nil {
					app.Application.SetFocus(screen.Filter)
				}
				routeKey(app, tcell.KeyDown, 0, tcell.ModNone)
				if !screen.List.HasFocus() {
					t.Fatal("Down from compare filter did not focus compare list")
				}
			},
		},
		{
			pattern: "ux-relations", escTo: "ux-resources",
			want: []string{"Esc close", "Enter open"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedUXResourceSet(t, app)
				app.ShowUXResources()
				app.ShowUXRelations(service.UXResourceSummary{Path: ".tasking/ux/scenarios/checkout.yaml", Kind: ux.ResourceScenario, ID: "checkout"})
			},
			verify: func(t *testing.T, app *App) {
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				newDrawnSimulation(t, app, 120, 40)
				if app.frontPage() == "" || app.mode == "" {
					t.Fatalf("Enter on relations left invalid front/mode: %q/%q", app.frontPage(), app.mode)
				}
			},
		},
		{
			pattern: "ux-replay", escTo: "main",
			want:   []string{"Esc close"},
			absent: []string{"Insert create"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				report := seedUXBaselineReport(t, app, "RPT-TEST-HINTS")
				app.ShowUXReplay(ux.ReplayOutcome{Baseline: report, Current: report})
			},
			verify: func(t *testing.T, app *App) {
				if hints := app.Actions.HintsFor(app.frontPage()); len(hintParts(hints)) != 1 {
					t.Fatalf("ux-replay should only show its close binding: %q", hints)
				}
			},
		},
		{
			pattern: "ux-resources", escTo: "main",
			want:   []string{"Insert create", "Down switch focus", "Esc close"},
			absent: []string{"Enter open"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedUXResourceSet(t, app)
				app.ShowUXResources()
			},
			verify: func(t *testing.T, app *App) {
				browser := app.activeUXResources
				routeKey(app, tcell.KeyDown, 0, tcell.ModNone)
				if !browser.List.HasFocus() {
					t.Fatal("Down from UX filter did not focus resources list")
				}
				if hints := app.Actions.HintsFor(app.frontPage()); !hasHintPart(hints, "Enter "+l10n.Tr("action.open")) || !hasHintPart(hints, "v "+l10n.Tr("action.relations")) {
					t.Fatalf("UX list focus hints = %q", hints)
				}
			},
		},
		{
			pattern: "ux-report-*", escTo: "ux-relations",
			want: []string{"Esc close"},
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedUXResourceSet(t, app)
				app.ShowUXResources()
				app.ShowUXRelations(service.UXResourceSummary{Path: ".tasking/ux/scenarios/checkout.yaml", Kind: ux.ResourceScenario, ID: "checkout"})
				report := seedUXBaselineReport(t, app, "RPT-TEST-HINTS")
				if _, err := app.ShowUXReport(report.ID); err != nil {
					t.Fatal(err)
				}
			},
			verify: func(t *testing.T, app *App) {
				if len(hintParts(app.Actions.HintsFor(app.frontPage()))) != 1 {
					t.Fatalf("ux-report hints should contain only close: %q", app.Actions.HintsFor(app.frontPage()))
				}
			},
		},
	}
}

func allContractPageCases() []nonTransientHintCase {
	first := contractPageOpeners()
	out := make([]nonTransientHintCase, 0, len(first)+20)
	out = append(out, agentEditorContractCase())
	out = append(out, first...)
	out = append(out, contractPageOpenersRest()...)
	out = append(out, contractPageOpenersExtra()...)
	return out
}

func sourcesIndexOf(s *LogicSourcesScreen, name string) int {
	for index, entry := range s.entries {
		if !entry.header && entry.file.Name == name {
			return index
		}
	}
	return -1
}

func matchHintPage(pattern, page string) bool {
	if pattern == page {
		return true
	}
	return strings.HasSuffix(pattern, "*") && strings.HasPrefix(page, strings.TrimSuffix(pattern, "*"))
}

var resourceFormShowPattern = regexp.MustCompile(`resourceFormBase\.show\("([a-z0-9-]+)"`)

func scannedNonTransientPages(t *testing.T) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range modePageCallPattern.FindAllStringSubmatch(string(data), -1) {
			if !transientModePages[match[1]] {
				seen[match[1]] = true
			}
		}
		for _, match := range resourceFormShowPattern.FindAllStringSubmatch(string(data), -1) {
			if !transientModePages[match[1]] {
				seen[match[1]] = true
			}
		}
	}
	return seen
}

func mainQuitHintPart(app *App) string {
	app.Actions.mu.RLock()
	defer app.Actions.mu.RUnlock()
	action, ok := app.Actions.actions[ActionQuit]
	if !ok {
		return ""
	}
	return bindingHint(action.Keys, action.Label, action.Icon, app.Actions.showIcons)
}

func TestNonTransientPageHintsContract(t *testing.T) {
	cases := allContractPageCases()
	seenTable := map[string]bool{}
	for _, tc := range cases {
		if seenTable[tc.pattern] {
			t.Fatalf("duplicate contract case pattern %q", tc.pattern)
		}
		seenTable[tc.pattern] = true
		if tc.verify == nil {
			t.Fatalf("contract case %q has no real-key verify function", tc.pattern)
		}
	}
	scanned := scannedNonTransientPages(t)
	for page := range scanned {
		if !seenTable[page] {
			t.Errorf("non-transient page %q from source scan has no contract case", page)
		}
	}
	for pattern := range seenTable {
		if strings.HasSuffix(pattern, "*") {
			if pattern != "ux-report-*" {
				t.Errorf("unexpected wildcard contract case %q", pattern)
			}
			continue
		}
		if !scanned[pattern] {
			t.Errorf("contract case %q is not a non-transient page switched to in source", pattern)
		}
	}

	// Every literal Pages target of a registered ScreenBinding must name a
	// real non-transient page or a registered transient overlay (wildcards
	// are limited to the dynamic report page prefix).
	probeApp, _ := newTestApp(t)
	for _, binding := range probeApp.Actions.screens {
		for _, target := range binding.Pages {
			if strings.HasSuffix(target, "*") {
				if target != "ux-report-*" {
					t.Errorf("ScreenBinding %s has unexpected wildcard Pages target %q", binding.ID, target)
				}
				continue
			}
			if !scanned[target] && !transientModePages[target] {
				t.Errorf("ScreenBinding %s references unknown page %q in Pages", binding.ID, target)
			}
		}
	}

	for _, tc := range cases {
		for _, size := range []struct{ w, h int }{{120, 40}, {80, 24}} {
			t.Run(fmt.Sprintf("%s/%dx%d", tc.pattern, size.w, size.h), func(t *testing.T) {
				app, task := newTestApp(t)
				tc.open(t, app, task.ID)
				page := app.frontPage()
				if !matchHintPage(tc.pattern, page) {
					t.Fatalf("frontPage = %q, want pattern %q", page, tc.pattern)
				}
				if app.mode != page || transientModePages[app.mode] {
					t.Fatalf("non-transient page mode = %q, frontPage = %q", app.mode, page)
				}

				key := modeKey(page)
				for _, lang := range l10n.Languages() {
					if !l10n.HasIn(lang.Code, key) {
						t.Errorf("mode label %s missing in locale %s", key, lang.Code)
					}
				}
				modeLabel := l10n.Tr(key)
				if modeLabel == "" || modeLabel == key {
					t.Fatalf("mode label for %q not localized: %q", page, modeLabel)
				}
				if header := app.Header.GetText(true); !strings.Contains(header, modeLabel) || strings.Contains(header, key) {
					t.Fatalf("header = %q, want localized mode label %q", header, modeLabel)
				}

				hints := app.Actions.HintsFor(page)
				assertScreenHintsUnique(t, app, page)
				for _, part := range hintParts(hints) {
					keyPart, label, ok := strings.Cut(part, " ")
					if !ok || strings.TrimSpace(label) == "" {
						t.Fatalf("malformed hint part %q on %q", part, page)
					}
					if l10n.Has(label) || strings.HasPrefix(label, "action.") || strings.HasPrefix(label, "tui.") {
						t.Fatalf("hint label %q looks like an untranslated key on %q", label, page)
					}
					_ = keyPart
				}
				if quitPart := mainQuitHintPart(app); page != "main" && quitPart != "" && hasHintPart(hints, quitPart) {
					t.Fatalf("main-only quit hint %q leaked onto non-main page %q", quitPart, page)
				}
				for _, want := range tc.want {
					if !hasHintPart(hints, want) {
						t.Errorf("page %q missing expected hint part %q: %q", page, want, hints)
					}
				}
				for _, absent := range tc.absent {
					if hasHintPart(hints, absent) {
						t.Errorf("page %q unexpectedly shows hint part %q: %q", page, absent, hints)
					}
				}
				for _, part := range hintParts(hints) {
					keyPart, _, _ := strings.Cut(part, " ")
					for _, badKey := range tc.absentKey {
						for _, k := range strings.Split(keyPart, "/") {
							if k == badKey {
								t.Errorf("page %q shows forbidden hint key %q in %q", page, badKey, part)
							}
						}
					}
				}

				app.Status.SetHints(app.hints())
				simulation := newDrawnSimulation(t, app, size.w, size.h)
				if app.frontPage() != page || app.mode != page {
					t.Fatalf("draw mutated front/mode to %q/%q", app.frontPage(), app.mode)
				}
				if content := simulationText(simulation, size.w, size.h); strings.TrimSpace(content) == "" {
					t.Fatalf("blank simulation render on %q", page)
				}

				// Overflow suffix of the drawn StatusView advertises `?` only
				// where pressing `?` is a live help/modal key on this page.
				helpActive := app.helpKeyActive()
				narrow := tcell.NewSimulationScreen("UTF-8")
				if err := narrow.Init(); err != nil {
					t.Fatal(err)
				}
				narrow.SetSize(40, 1)
				app.Status.SetRect(0, 0, 40, 1)
				app.Status.Draw(narrow)
				footerRow := strings.TrimSpace(simulationText(narrow, 40, 1))
				narrow.Fini()
				overflowed := tview.TaggedStringWidth(" "+app.hints()+" ") > 40
				if !helpActive && strings.Contains(footerRow, "?") {
					t.Fatalf("page %q overflow footer advertises ? while help key inactive: %q", page, footerRow)
				}
				if helpActive && overflowed && !strings.Contains(footerRow, "?") {
					t.Fatalf("page %q overflow footer lost ? suffix although help key active: %q", page, footerRow)
				}

				hasEscHint := false
				for _, part := range hintParts(app.Actions.HintsFor(page)) {
					keyPart, _, _ := strings.Cut(part, " ")
					for _, k := range strings.Split(keyPart, "/") {
						if k == "Esc" {
							hasEscHint = true
						}
					}
				}
				if tc.escTo == "" {
					if hasEscHint {
						t.Fatalf("page %q advertises Esc without expected target in test", page)
					}
				} else {
					if !hasEscHint {
						t.Fatalf("page %q does not advertise Esc in hints: %q", page, app.Actions.HintsFor(page))
					}
					routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
					assertModeAndFront(t, app, tc.escTo)
				}

				appVerify, taskVerify := newTestApp(t)
				tc.open(t, appVerify, taskVerify.ID)
				tc.verify(t, appVerify)
			})
		}
	}
}

type transientHintCase struct {
	page      string
	mode      string
	open      func(t *testing.T, app *App, taskID domain.ID)
	verifyKey func(t *testing.T, app *App)
}

func seedOpenPersonalEditor(t *testing.T, app *App) *LogicEditorScreen {
	t.Helper()
	seedLogicPersonalFile(t, app, "mine.lisp", "(defn mine [] 1)\n")
	sources := app.ShowLogicSources()
	editor := sources.OpenEditorAt(personalLogicEntryIndex(t, sources, "mine.lisp"))
	if editor == nil {
		t.Fatal("OpenEditorAt returned nil")
	}
	return editor
}

func contractTransientCases() []transientHintCase {
	return []transientHintCase{
		{
			page: "agent-permission", mode: "agent",
			open: func(t *testing.T, app *App, _ domain.ID) {
				app.Pages.AddAndSwitchToPage("agent", tview.NewTextView(), true)
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				shown := make(chan struct{})
				done := make(chan struct{})
				var once sync.Once
				app.queueUpdate = func(update func()) {
					update()
					once.Do(func() { close(shown) })
				}
				go func() {
					_, _ = app.authorizeAgent(ctx, acpclient.PermissionRequest{Operation: "edit", Path: "file.go", Detail: "edit file"})
					close(done)
				}()
				select {
				case <-shown:
				case <-time.After(2 * time.Second):
					cancel()
					t.Fatal("agent-permission modal did not open")
				}
				t.Cleanup(func() {
					cancel()
					select {
					case <-done:
					case <-time.After(2 * time.Second):
						t.Error("authorizeAgent goroutine leaked after test")
					}
				})
			},
		},
		{
			page: "confirm-delete", mode: "main",
			open: func(t *testing.T, app *App, taskID domain.ID) {
				app.ConfirmDelete(taskID)
			},
		},
		{
			page: "group-delete", mode: "main",
			open: func(t *testing.T, app *App, taskID domain.ID) {
				app.epicGroups = &treeGroups{
					names: map[state.GroupID]string{"g1": "Contract group"},
					epics: map[state.GroupID][]domain.ID{"g1": {taskID}},
				}
				app.ConfirmDeleteGroup(state.GroupID("g1"))
			},
		},
		{
			page: "logic-delete-confirm", mode: "logic",
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedLogicPersonalFile(t, app, "mine.lisp", "(defn mine [] 1)\n")
				sources := app.ShowLogicSources()
				sources.List.SetCurrentItem(personalLogicEntryIndex(t, sources, "mine.lisp"))
				if sources.ShowDeleteConfirm() == nil {
					t.Fatal("ShowDeleteConfirm returned nil")
				}
			},
		},
		{
			page: "logic-external", mode: "logic-editor",
			open: func(t *testing.T, app *App, _ domain.ID) {
				editor := seedOpenPersonalEditor(t, app)
				editor.confirmExternal(&storage.ResourceConflict{Path: "mine.lisp", Content: []byte("external\n")})
			},
		},
		{
			page: "logic-rename-confirm", mode: "logic-rename",
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedLogicPersonalFile(t, app, "mine.lisp", "(defn mine [] 1)\n")
				sources := app.ShowLogicSources()
				sources.List.SetCurrentItem(personalLogicEntryIndex(t, sources, "mine.lisp"))
				form := sources.ShowRenameForm()
				form.name.SetText("renamed.lisp")
				form.submit()
			},
		},
		{
			page: "logic-unsaved", mode: "logic-editor",
			open: func(t *testing.T, app *App, _ domain.ID) {
				editor := seedOpenPersonalEditor(t, app)
				editor.Area.Replace(0, editor.Area.GetTextLength(), "(defn mine [] 99)\n")
				editor.confirmDiscard()
			},
		},
		{
			page: "persona-save-confirm", mode: "persona-form",
			open: func(t *testing.T, app *App, _ domain.ID) {
				if _, err := app.ShowPersonaCreate(); err != nil {
					t.Fatal(err)
				}
				showSaveWarningsConfirm(app, "persona-save-confirm", []ux.ResourceIssue{{Field: "name", Message: "reference"}}, func() {}, func() {})
			},
		},
		{
			page: "regression-plan-delete", mode: "regressions",
			open: func(t *testing.T, app *App, taskID domain.ID) {
				plan := seedContractRegressionPlan(t, app, taskID)
				screen := app.ShowRegressionPlans(taskID)
				screen.requestDeletePlan(plan.ID)
			},
		},
		{
			page: "regression-plan-form-confirm", mode: "regression-plan-form",
			open: func(t *testing.T, app *App, taskID domain.ID) {
				form := app.ShowRegressionPlanCreate(taskID)
				form.title.SetText("Dirty plan title")
				form.requestClose()
			},
		},
		{
			page: "regression-plan-form-conflict", mode: "regression-plan-form",
			open: func(t *testing.T, app *App, taskID domain.ID) {
				form := app.ShowRegressionPlanCreate(taskID)
				form.showConflict()
			},
		},
		{
			page: "regression-run-confirm", mode: "regression-run",
			open: func(t *testing.T, app *App, taskID domain.ID) {
				plan := seedContractRegressionPlan(t, app, taskID)
				run := app.ShowRegressionRun(plan)
				result := run.results[plan.Cases[0].ID]
				result.Note = "draft note"
				run.results[plan.Cases[0].ID] = result
				run.requestClose()
			},
		},
		{
			page: "resource-confirm", mode: "resource",
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedUXResourceSet(t, app)
				editor, err := app.ShowResourceEditor(".agents/skills/ux-researcher/loop.md")
				if err != nil {
					t.Fatal(err)
				}
				editor.Editor.SetText("draft changed text\n", true)
				editor.requestClose()
			},
		},
		{
			page: "scenario-save-confirm", mode: "scenario-form",
			open: func(t *testing.T, app *App, _ domain.ID) {
				if _, err := app.ShowScenarioCreate(); err != nil {
					t.Fatal(err)
				}
				showSaveWarningsConfirm(app, "scenario-save-confirm", []ux.ResourceIssue{{Field: "goal", Message: "reference"}}, func() {}, func() {})
			},
		},
		{
			page: "ux-baseline-save-confirm", mode: "ux-baseline-save",
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedUXBaselineReport(t, app, "RPT-TEST-HINTS")
				screen := app.ShowUXBaselineCreate()
				screen.nameField.SetText("contract-baseline")
				screen.List.SetCurrentItem(0)
				screen.requestSave()
			},
		},
	}
}

func TestTransientOverlayHintsContract(t *testing.T) {
	cases := contractTransientCases()
	byPage := map[string]bool{}
	for _, tc := range cases {
		if byPage[tc.page] {
			t.Fatalf("duplicate transient case %q", tc.page)
		}
		byPage[tc.page] = true
	}
	if len(cases) != len(transientModePages) {
		t.Fatalf("transient cases count = %d, want %d", len(cases), len(transientModePages))
	}
	for page := range transientModePages {
		if !byPage[page] {
			t.Errorf("transient page %q missing from contract table", page)
		}
	}

	expectedModalHints := func() string {
		return "Tab/Backtab " + l10n.Tr("action.switch_focus") + " · Enter " + l10n.Tr("action.select") + " · Esc " + l10n.Tr("action.cancel")
	}

	for _, tc := range cases {
		for _, size := range []struct{ w, h int }{{120, 40}, {80, 24}} {
			t.Run(fmt.Sprintf("%s/%dx%d", tc.page, size.w, size.h), func(t *testing.T) {
				app, task := newTestApp(t)
				tc.open(t, app, task.ID)
				if app.frontPage() != tc.page || app.mode != tc.mode {
					t.Fatalf("overlay front/mode = %q/%q, want %q over %q", app.frontPage(), app.mode, tc.page, tc.mode)
				}
				if key := modeKey(tc.page); strings.Contains(app.Header.GetText(true), key) || !strings.Contains(app.Header.GetText(true), l10n.Tr(modeKey(tc.mode))) {
					t.Fatalf("overlay header = %q, want underlying mode header only", app.Header.GetText(true))
				}
				for _, lang := range l10n.Languages() {
					if l10n.HasIn(lang.Code, modeKey(tc.page)) {
						t.Errorf("transient overlay %q has mode key %s in %s", tc.page, modeKey(tc.page), lang.Code)
					}
				}

				hints := app.Actions.HintsFor(app.frontPage())
				assertScreenHintsUnique(t, app, tc.page)
				if hints != expectedModalHints() {
					t.Fatalf("overlay hints = %q, want only modal hints %q", hints, expectedModalHints())
				}
				if underlyingHints := app.Actions.HintsFor(tc.mode); underlyingHints == hints && tc.mode != "main" {
					t.Fatalf("overlay hints equal underlying page hints on %q", tc.mode)
				}
				if app.hints() != hints {
					t.Fatalf("app.hints() = %q, want HintsFor(frontPage) = %q", app.hints(), hints)
				}

				app.Status.SetHints(app.hints())
				newDrawnSimulation(t, app, size.w, size.h)
				if app.frontPage() != tc.page || app.mode != tc.mode {
					t.Fatalf("overlay draw changed front/mode to %q/%q", app.frontPage(), app.mode)
				}

				// Esc on the real modal closes the overlay and restores the underlying page/mode.
				routeKey(app, tcell.KeyEscape, 0, tcell.ModNone)
				if app.Pages.HasPage(tc.page) {
					t.Fatalf("Esc did not remove transient page %q", tc.page)
				}
				if app.frontPage() != tc.mode || app.mode != tc.mode {
					t.Fatalf("after overlay Esc front/mode = %q/%q, want %q", app.frontPage(), app.mode, tc.mode)
				}
			})
		}

		t.Run(tc.page+"/modal-keys", func(t *testing.T) {
			// Tab moves focus between real modal buttons and Enter activates the
			// newly focused button, while default Enter activates Cancel on
			// confirm-delete and Esc never confirms.
			app, task := newTestApp(t)
			tc.open(t, app, task.ID)
			switch tc.page {
			case "confirm-delete":
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				if app.Pages.HasPage("confirm-delete") {
					t.Fatal("default Enter on confirm-delete did not close modal")
				}
				entity, err := app.Service.Get(task.ID)
				if err != nil || entity.DeletedAt != nil {
					t.Fatalf("default Enter on confirm-delete deleted entity (err=%v)", err)
				}

				app2, task2 := newTestApp(t)
				app2.ConfirmDelete(task2.ID)
				routeKey(app2, tcell.KeyTab, 0, tcell.ModNone)
				routeKey(app2, tcell.KeyEnter, 0, tcell.ModNone)
				if app2.Pages.HasPage("confirm-delete") {
					t.Fatal("Tab+Enter on confirm-delete did not close modal")
				}
				entity2, err2 := app2.Service.Get(task2.ID)
				if err2 == nil && entity2.DeletedAt == nil {
					t.Fatal("Tab+Enter on confirm-delete should activate the Delete button after Cancel, task still active")
				}
			case "logic-unsaved":
				// Tab switches buttons on the discard modal without leaving it.
				beforeFront := app.frontPage()
				routeKey(app, tcell.KeyTab, 0, tcell.ModNone)
				if app.frontPage() != beforeFront || app.mode != tc.mode {
					t.Fatalf("Tab on logic-unsaved changed front/mode to %q/%q", app.frontPage(), app.mode)
				}
			}
		})
	}
}

func TestHintFocusVariantsAndDeletedReadOnlyContract(t *testing.T) {
	type variant struct {
		name  string
		open  func(t *testing.T, app *App, taskID domain.ID)
		check func(t *testing.T, app *App)
	}
	variants := []variant{
		{
			name: "ux-baseline-save-list-up-to-filter",
			open: func(t *testing.T, app *App, _ domain.ID) { app.ShowUXBaselineCreate() },
			check: func(t *testing.T, app *App) {
				screen := app.activeUXBaselineSave
				routeKey(app, tcell.KeyDown, 0, tcell.ModNone)
				if !screen.List.HasFocus() || screen.List.GetCurrentItem() != 0 {
					t.Fatalf("baseline-save Down did not focus list item 0: focus=%v item=%d", screen.List.HasFocus(), screen.List.GetCurrentItem())
				}
				routeKey(app, tcell.KeyUp, 0, tcell.ModNone)
				if !screen.Filter.HasFocus() {
					t.Fatal("Up on first baseline-save list item did not return focus to filter")
				}
			},
		},
		{
			name: "ux-compare-list-up-to-filter",
			open: func(t *testing.T, app *App, _ domain.ID) {
				report := seedUXBaselineReport(t, app, "RPT-TEST-HINTS")
				seedUXBaseline(t, app, "test-baseline", report.ID, false)
				baseline, err := app.Service.LoadUXBaseline("test-baseline")
				if err != nil {
					t.Fatal(err)
				}
				app.ShowUXCompare(baseline)
			},
			check: func(t *testing.T, app *App) {
				screen := app.activeUXCompare
				routeKey(app, tcell.KeyDown, 0, tcell.ModNone)
				if !screen.List.HasFocus() {
					t.Fatal("compare Down did not focus list")
				}
				routeKey(app, tcell.KeyUp, 0, tcell.ModNone)
				if !screen.Filter.HasFocus() {
					t.Fatal("Up on first compare list item did not return focus to filter")
				}
			},
		},
		{
			name: "deleted-regression-plan-viewer",
			open: func(t *testing.T, app *App, taskID domain.ID) {
				plan := seedContractRegressionPlan(t, app, taskID)
				if _, err := app.Service.DeleteRegressionPlan(t.Context(), plan.ID, nil); err != nil {
					t.Fatal(err)
				}
				screen := app.ShowRegressionPlans(taskID)
				screen.includeDeleted = true
				screen.Refresh()
				row := -1
				for index, listed := range screen.plans {
					if listed.ID == plan.ID {
						row = index + 1
						break
					}
				}
				if row < 1 || screen.OpenPlan(row) == nil {
					t.Fatal("deleted plan not found in includeDeleted browser")
				}
			},
			check: func(t *testing.T, app *App) {
				assertModeAndFront(t, app, "regression-plan")
				hints := app.Actions.HintsFor(app.frontPage())
				for _, want := range []string{"Esc close", "u " + l10n.Tr("action.restore"), "h history"} {
					if !hasHintPart(hints, want) {
						t.Fatalf("deleted plan viewer missing hint %q: %q", want, hints)
					}
				}
				for _, absent := range []string{"e edit", "r run", "Delete delete plan"} {
					if hasHintPart(hints, absent) {
						t.Fatalf("deleted plan viewer leaks edit/run hint %q: %q", absent, hints)
					}
				}
				routeRune(app, '?')
				assertModeAndFront(t, app, "help")
			},
		},
		{
			name: "logic-quick-open-list-enter-opens-match",
			open: func(t *testing.T, app *App, _ domain.ID) {
				seedLogicPersonalFile(t, app, "mine.lisp", "(defn mine [] 1)\n")
				app.ShowLogicSources().ShowLogicQuickOpen()
			},
			check: func(t *testing.T, app *App) {
				quick := app.activeLogicQuickOpen
				app.Application.SetFocus(quick.Input)
				for _, r := range "mine" {
					routeRune(app, r)
				}
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				if !quick.List.HasFocus() {
					t.Fatal("quick-open Enter did not focus list")
				}
				hints := app.Actions.HintsFor(app.frontPage())
				if !hasHintPart(hints, "Enter "+l10n.Tr("action.open")) || hasHintPart(hints, "Enter list") {
					t.Fatalf("quick-open list hints = %q", hints)
				}
				routeKey(app, tcell.KeyEnter, 0, tcell.ModNone)
				if app.frontPage() == "logic-quick-open" || app.mode != app.frontPage() {
					t.Fatalf("Enter open on quick-open list did not open a page: front/mode = %q/%q", app.frontPage(), app.mode)
				}
			},
		},
	}

	for _, v := range variants {
		for _, size := range []struct{ w, h int }{{120, 40}, {80, 24}} {
			t.Run(fmt.Sprintf("%s/%dx%d", v.name, size.w, size.h), func(t *testing.T) {
				app, task := newTestApp(t)
				v.open(t, app, task.ID)
				newDrawnSimulation(t, app, size.w, size.h)
				v.check(t, app)
				assertScreenHintsUnique(t, app, app.frontPage())
			})
		}
	}
}
