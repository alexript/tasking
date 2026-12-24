package tui

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/gdamore/tcell/v2"
)

var modePageCallPattern = regexp.MustCompile(`\b(?:AddAndSwitchToPage|SwitchToPage|AddPage|showSaveWarningsConfirm)\("([a-z0-9-]+)"`)

// TestModeKeysCoverEveryPage fails when a page the TUI switches to has no
// mode.* key in some locale and is not registered as a transient overlay;
// without a key the header would show the raw localization key.
func TestModeKeysCoverEveryPage(t *testing.T) {
	seen := map[string]bool{}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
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
			seen[match[1]] = true
		}
	}
	if len(seen) == 0 {
		t.Fatal("page scan found no pages")
	}
	pages := make([]string, 0, len(seen))
	for page := range seen {
		pages = append(pages, page)
	}
	sort.Strings(pages)
	for _, page := range pages {
		key := modeKey(page)
		if transientModePages[page] {
			if l10n.HasIn(l10n.DefaultLocale, key) {
				t.Errorf("transient page %q must not define %s", page, key)
			}
			continue
		}
		for _, language := range l10n.Languages() {
			if !l10n.HasIn(language.Code, key) {
				t.Errorf("page %q has no %s in %s", page, key, language.Code)
			}
		}
	}
	for _, language := range l10n.Languages() {
		if !l10n.HasIn(language.Code, modeKey("ux-report-01MAABC")) {
			t.Errorf("dynamic report page has no %s in %s", modeKey("ux-report-01MAABC"), language.Code)
		}
	}
}

func TestSetModeLocalizedAndTransientOverlays(t *testing.T) {
	app, task := newTestApp(t)
	if app.mode != "main" {
		t.Fatalf("initial mode = %q", app.mode)
	}
	if header := app.Header.GetText(true); !strings.Contains(header, l10n.Tr("mode.main")) {
		t.Fatalf("header = %q", header)
	}

	plan, err := app.Service.CreateRegressionPlan(t.Context(), service.CreateRegressionPlanInput{
		EntityID: task.ID, Title: "Login regression", Description: "End to end login checks",
		Cases: []domain.RegressionCase{
			{Title: "Valid login", Steps: []string{"Open login", "Submit"}, Expected: "Dashboard opens", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	app.Select(task.ID)
	app.handleKey(tcell.NewEventKey(tcell.KeyRune, 'g', tcell.ModNone))
	if app.mode != "regressions" {
		t.Fatalf("browser mode = %q", app.mode)
	}
	browserHeader := app.Header.GetText(true)
	if !strings.Contains(browserHeader, l10n.Tr("mode.regressions")) {
		t.Fatalf("header = %q", browserHeader)
	}

	app.setMode("confirm-delete")
	if app.mode != "regressions" || app.Header.GetText(true) != browserHeader {
		t.Fatalf("transient overlay changed mode to %q", app.mode)
	}

	app.setMode("ux-report-01MAABC")
	if app.mode != "ux-report-01MAABC" {
		t.Fatalf("report mode = %q", app.mode)
	}
	if header := app.Header.GetText(true); !strings.Contains(header, l10n.Tr("mode.ux-report")) {
		t.Fatalf("header = %q", header)
	}

	app.Pages.SwitchToPage("regression-plan")
	if app.mode != "regression-plan" {
		t.Fatalf("viewer mode = %q", app.mode)
	}
	if header := app.Header.GetText(true); !strings.Contains(header, l10n.Tr("mode.regression-plan")) {
		t.Fatalf("header = %q", header)
	}
	_ = plan
}
