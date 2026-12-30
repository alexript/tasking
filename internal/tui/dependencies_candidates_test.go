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

func candidateIDs(editor *DependencyEditor) []domain.ID {
	ids := make([]domain.ID, 0, len(editor.matches))
	for _, match := range editor.matches {
		ids = append(ids, match.Entity.ID)
	}
	return ids
}

func TestDependencyCandidatesExcludeSelfAndCurrentAtSizes(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, selfTask := newTestApp(t)
			simulation := tcell.NewSimulationScreen("UTF-8")
			if err := simulation.Init(); err != nil {
				t.Fatal(err)
			}
			defer simulation.Fini()
			simulation.SetSize(size.width, size.height)
			app.Application.SetScreen(simulation)

			storyID := selfTask.ParentID
			existing, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Already linked task", ParentID: storyID})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Addable alpha task", ParentID: storyID}); err != nil {
				t.Fatal(err)
			}
			if _, err := app.Service.Create(t.Context(), service.CreateInput{Kind: domain.KindTask, Title: "Addable beta task", ParentID: storyID}); err != nil {
				t.Fatal(err)
			}
			if err := app.Service.AddDependencies(t.Context(), selfTask.ID, []domain.ID{existing.ID}); err != nil {
				t.Fatal(err)
			}

			editor := app.ShowDependencies(selfTask.ID)
			defer editor.Close()
			editor.Layout.SetRect(0, 0, size.width, size.height)
			editor.Layout.Draw(simulation)
			simulation.Show()

			assertNoSelfOrCurrent := func() {
				t.Helper()
				for _, id := range candidateIDs(editor) {
					if id == selfTask.ID || id == existing.ID {
						t.Fatalf("forbidden candidate %s in matches: %v", id, candidateIDs(editor))
					}
				}
				for i := 0; i < editor.Candidates.GetItemCount(); i++ {
					main, _ := editor.Candidates.GetItemText(i)
					if strings.Contains(main, "Already linked task") || strings.Contains(main, selfTask.Title) {
						t.Fatalf("forbidden candidate row %q in Candidates", main)
					}
				}
			}
			assertNoSelfOrCurrent()

			foundCandidatesControl := false
			for _, control := range app.UXControls() {
				switch control.ControlID {
				case "dependencies.candidates":
					foundCandidatesControl = control.Visible
					if strings.Contains(control.Text, "Already linked task") || strings.Contains(control.Value, selfTask.Title) {
						t.Fatalf("UX control dependencies.candidates leaked excluded items: %+v", control)
					}
				case "dependencies.current":
					if !strings.Contains(control.Text, "Already linked task") {
						t.Fatalf("UX control dependencies.current missing existing link: %q", control.Text)
					}
				}
			}
			if !foundCandidatesControl {
				t.Fatal("dependencies.candidates UX control not visible on dependencies page")
			}

			// Default first candidate without filtering is a real candidate: 'a' adds it cleanly.
			if editor.Candidates.GetItemCount() != 2 {
				t.Fatalf("initial candidates count = %d, want 2", editor.Candidates.GetItemCount())
			}
			app.Application.SetFocus(editor.Candidates)
			beforeCount := editor.Current.GetItemCount()
			editor.Layout.InputHandler()(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone), func(p tview.Primitive) { app.Application.SetFocus(p) })
			after, err := app.Service.Get(selfTask.ID)
			if err != nil {
				t.Fatal(err)
			}
			if editor.Current.GetItemCount() != beforeCount+1 || len(after.DependsOn) != 2 {
				t.Fatalf("a on first candidate did not add dependency: current=%d deps=%v", editor.Current.GetItemCount(), after.DependsOn)
			}
			if strings.Contains(app.Status.GetText(true), "Error:") {
				t.Fatalf("a on first candidate produced status error: %s", app.Status.GetText(true))
			}
			if editor.Candidates.GetItemCount() != 1 {
				t.Fatalf("candidates list did not shrink after add: count=%d", editor.Candidates.GetItemCount())
			}
			assertNoSelfOrCurrent()
			// Remaining added dependency (either alpha or beta) is also excluded now.
			remainingBeforeFilter := candidateIDs(editor)
			if len(remainingBeforeFilter) != 1 {
				t.Fatalf("remaining matches = %v, want 1", remainingBeforeFilter)
			}

			// Filter that previously matched self first: self is excluded, Enter from Search adds real candidate.
			editor.Search.SetText("Addable")
			app.Application.SetFocus(editor.Search)
			editor.Layout.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(p tview.Primitive) { app.Application.SetFocus(p) })
			final, err := app.Service.Get(selfTask.ID)
			if err != nil {
				t.Fatal(err)
			}
			if len(final.DependsOn) != 3 {
				t.Fatalf("Enter from fuzzy filter did not add real candidate: deps=%v", final.DependsOn)
			}
			if editor.Candidates.GetItemCount() != 0 || len(editor.matches) != 0 {
				t.Fatalf("candidates should be empty once all other tasks are linked: count=%d matches=%d", editor.Candidates.GetItemCount(), len(editor.matches))
			}
			assertNoSelfOrCurrent()

			// Empty candidates list hides a add and r remove hints and stays harmless.
			app.Application.SetFocus(editor.Candidates)
			hints := app.Actions.HintsFor("dependencies")
			if strings.Contains(hints, "a "+l10n.Tr("action.add")) || strings.Contains(hints, "r "+l10n.Tr("action.remove")) {
				t.Fatalf("empty candidates hints still advertise add/remove: %q", hints)
			}
			editor.Layout.InputHandler()(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone), func(p tview.Primitive) { app.Application.SetFocus(p) })
			finalAgain, _ := app.Service.Get(selfTask.ID)
			if len(finalAgain.DependsOn) != 3 {
				t.Fatalf("a on empty candidates changed dependencies: %v", finalAgain.DependsOn)
			}
		})
	}
}
