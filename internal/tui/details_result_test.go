package tui

import (
	"fmt"
	"strings"
	"testing"
)

func TestDetailsShowCompletionAndResultAcrossStates(t *testing.T) {
	for _, size := range []struct{ width, height int }{{120, 40}, {80, 24}} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			app, task := newTestApp(t)
			text := func() string {
				app.Select(task.ID)
				return simulationText(newDrawnSimulation(t, app, size.width, size.height), size.width, size.height)
			}
			if content := text(); strings.Contains(content, "Completed at:") || strings.Contains(content, "Result:") {
				t.Fatalf("open entity unexpectedly shows completion fields:\n%s", content)
			}

			if err := app.Service.Complete(t.Context(), task.ID); err != nil {
				t.Fatal(err)
			}
			if content := text(); !strings.Contains(content, "Completed at:") || strings.Contains(content, "Result:") {
				t.Fatalf("done entity without result has incorrect details:\n%s", content)
			}

			if err := app.Service.Reopen(t.Context(), task.ID); err != nil {
				t.Fatal(err)
			}
			result := "**Fixed** via tested commit"
			if err := app.Service.CompleteWithResult(t.Context(), task.ID, &result); err != nil {
				t.Fatal(err)
			}
			content := text()
			for _, wanted := range []string{"Completed at:", "Result:", "Fixed", "via tested commit"} {
				if !strings.Contains(content, wanted) {
					t.Fatalf("done entity details miss %q:\n%s", wanted, content)
				}
			}
			if strings.Contains(content, "**Fixed**") {
				t.Fatalf("result Markdown was not rendered:\n%s", content)
			}

			if err := app.Service.Reopen(t.Context(), task.ID); err != nil {
				t.Fatal(err)
			}
			content = text()
			if !strings.Contains(content, "Reopened at:") || !strings.Contains(content, "Result:") || !strings.Contains(content, "Fixed") {
				t.Fatalf("reopened entity lost reopen marker or result:\n%s", content)
			}
			if strings.Contains(content, "Completed at:") {
				t.Fatalf("reopened entity keeps a completion timestamp in the view:\n%s", content)
			}
		})
	}
}
