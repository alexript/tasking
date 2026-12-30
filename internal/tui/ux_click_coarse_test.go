package tui

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func openSearchUXDriver(t *testing.T, driver *UXDriver) *SearchScreen {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	performUXAction(t, driver, ctx, ux.Action{Key: &ux.KeyAction{Key: "/"}})
	search := driver.App.activeSearch
	if search == nil {
		t.Fatalf("search screen did not open after '/' key")
	}
	return search
}

func TestUXDriverClickCoarseControlUsesRecordedPointInsideBounds(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	search := openSearchUXDriver(t, driver)

	var px, py, filterY int
	if err := driver.syncWith(ctx, func() {
		_, fy, _, _ := search.Controls.GetRect()
		filterY = fy
		x, y, _, _ := search.parent.GetRect()
		px, py = x+5, y
	}); err != nil {
		t.Fatal(err)
	}
	if py == filterY {
		t.Fatalf("parent row %d collides with filter panel origin row %d", py, filterY)
	}
	gotX, gotY, err := driver.controlClickPoint(ctx, "search.filters", px, py)
	if err != nil || gotX != px || gotY != py {
		t.Fatalf("controlClickPoint = (%d,%d), %v; want (%d,%d)", gotX, gotY, err, px, py)
	}

	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "search.filters", X: px, Y: py}})
	performUXAction(t, driver, ctx, ux.Action{Text: &ux.TextAction{Text: "PARENT-VALUE-99"}})
	if got := search.parent.GetText(); got != "PARENT-VALUE-99" {
		t.Fatalf("parent filter text = %q, want %q; text went to another field of coarse form", got, "PARENT-VALUE-99")
	}
	if got := search.Query.GetText(); got != "" {
		t.Fatalf("search query changed to %q on parent field click", got)
	}
	if got := search.minPriority.GetText(); got != "" {
		t.Fatalf("min priority changed to %q on parent field click", got)
	}

	// Layout shift: a recorded point that is now outside the coarse control's
	// bounds falls back to the current center of the control.
	centerX, centerY, err := driver.controlClickPoint(ctx, "search.filters", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	bx, by, bw, bh := search.Controls.GetRect()
	if centerX != bx+bw/2 || centerY != by+bh/2 {
		t.Fatalf("coordinate-less fallback = (%d,%d), want center (%d,%d)", centerX, centerY, bx+bw/2, by+bh/2)
	}
}

func TestUXDriverClickCoarseControlDoesNotBreakOpenDropDown(t *testing.T) {
	driver := startTestUXDriver(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	search := openSearchUXDriver(t, driver)

	var fieldX, fieldY int
	if err := driver.syncWith(ctx, func() {
		ix, iy, _, _ := search.kind.GetInnerRect()
		fieldX, fieldY = ix, iy
		search.kind.SetCurrentOption(0)
		search.kind.InputHandler()(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), func(p tview.Primitive) {
			driver.App.Application.SetFocus(p)
		})
	}); err != nil {
		t.Fatal(err)
	}
	if !search.kind.IsOpen() {
		t.Fatal("kind drop-down list is not open")
	}
	snap, err := driver.Snapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ox, oy := -1, -1
	markerX, markerY := -1, -1
	lines := strings.Split(snap.Text, "\n")
	for y := 0; y < len(lines); y++ {
		line := lines[y]
		if col := strings.Index(line, ">"); col >= 0 && col < 70 && !strings.Contains(line, "switch focus") {
			markerX, markerY = col, y
			break
		}
	}
	if markerY >= 0 {
		oy = markerY + 1
		ox = markerX + 5
	}
	if ox < 0 || oy < 0 || oy >= len(lines) {
		t.Fatalf("option list marker row not found (field at %d,%d):\n%s", fieldX, fieldY, snap.Text)
	}
	optionWord := regexp.MustCompile(`\b(epic|story|task|subtask|bug)\b`).FindString(lines[oy])
	if optionWord == "" {
		t.Fatalf("no option label on target row %d: %q", oy, lines[oy])
	}

	gotX, gotY, err := driver.controlClickPoint(ctx, "search.filters", ox, oy)
	if err != nil || gotX != ox || gotY != oy {
		t.Fatalf("option row click point = (%d,%d), %v; want exact (%d,%d) inside search.filters", gotX, gotY, err, ox, oy)
	}
	performUXAction(t, driver, ctx, ux.Action{Click: &ux.ClickAction{ControlID: "search.filters", X: ox, Y: oy}})
	idx, text := search.kind.GetCurrentOption()
	if search.kind.IsOpen() || !strings.EqualFold(strings.TrimSpace(text), optionWord) {
		t.Fatalf("selected option after coarse click on open list = (%d, %q), open=%v; want %q selected and list closed", idx, text, search.kind.IsOpen(), optionWord)
	}
}
