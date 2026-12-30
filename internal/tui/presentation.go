package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/alexript/tasking/internal/domain"
	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/theme"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const ActionHelp ActionID = "help.open"

type appPages struct {
	*tview.Pages
	app *App
}

func newAppPages(app *App) *appPages {
	pages := &appPages{Pages: tview.NewPages(), app: app}
	app.setMode("main")
	return pages
}

func (p *appPages) AddAndSwitchToPage(name string, item tview.Primitive, visible bool) *tview.Pages {
	p.Pages.AddAndSwitchToPage(name, item, visible)
	p.app.setMode(name)
	p.app.refreshHints()
	return p.Pages
}

func (p *appPages) SwitchToPage(name string) *tview.Pages {
	p.Pages.SwitchToPage(name)
	p.app.setMode(name)
	p.app.refreshHints()
	return p.Pages
}

// transientModePages are overlay dialogs rendered on top of the current
// screen. They keep its mode and header; only bindings explicitly assigned to
// the overlay appear in the footer.
var transientModePages = map[string]bool{
	"agent-permission":              true,
	"confirm-delete":                true,
	"group-delete":                  true,
	"logic-external":                true,
	"logic-delete-confirm":          true,
	"logic-rename-confirm":          true,
	"logic-unsaved":                 true,
	"persona-save-confirm":          true,
	"regression-plan-delete":        true,
	"regression-plan-form-confirm":  true,
	"regression-plan-form-conflict": true,
	"regression-run-confirm":        true,
	"resource-confirm":              true,
	"scenario-save-confirm":         true,
	"ux-baseline-save-confirm":      true,
}

// modeKey maps a page name to its localization key. Dynamic report pages
// share one key because their page names carry the report ID.
func modeKey(page string) string {
	if strings.HasPrefix(page, "ux-report-") {
		return "mode.ux-report"
	}
	return "mode." + page
}

func (a *App) frontPage() string {
	if a.Pages == nil {
		return "main"
	}
	page, _ := a.Pages.GetFrontPage()
	if page == "" {
		return "main"
	}
	return page
}

func (a *App) hints() string {
	return a.Actions.HintsFor(a.frontPage())
}

// helpKeyActive reports whether pressing `?` acts as a help key on the
// current page. It uses widget/registry state without Application.GetFocus()
// because StatusView.Draw runs under tview's application lock.
func (a *App) helpKeyActive() bool {
	if a.frontPage() == "main" {
		return a.Actions.Available(ActionHelp)
	}
	return a.Actions.ScreenKeyActive(a.frontPage(), runeBinding('?'))
}

func (a *App) refreshHints() {
	if a.Status.hints {
		a.Status.SetHints(a.hints())
	}
}

func (a *App) setMode(mode string) {
	if transientModePages[mode] {
		return
	}
	key := modeKey(mode)
	if !l10n.Has(key) {
		// A page without a localized mode keeps the previous header and
		// hints; the contract test fails for such pages unless they are
		// transient.
		return
	}
	a.mode = mode
	a.Header.SetText("tasking · " + a.Service.Root() + " · " + l10n.Tr(key))
	// A pending status message or error survives the page switch; hints are
	// recomputed for the new mode on the next keypress.
	if a.Status.hints {
		a.Status.SetHints(a.hints())
	}
}

func kindLabel(kind domain.Kind) string {
	return l10n.Tr("kind." + string(kind))
}

func stateLabel(state domain.State) string {
	return l10n.Tr("state." + string(state))
}

func (a *App) configInt(key string) int {
	value, err := a.Config.Int(key)
	if err != nil {
		a.setError(err)
		return 0
	}
	return value
}

func (a *App) beginOperation() {
	a.queueUpdate(func() {
		a.spinnerOps++
		if a.spinnerOps > 1 {
			return
		}
		done := make(chan struct{})
		a.spinnerDone = done
		go func() {
			ticker := time.NewTicker(80 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-done:
					return
				case <-ticker.C:
					a.queueUpdate(a.Spinner.Pulse)
				}
			}
		}()
	})
}

func (a *App) endOperation() {
	a.queueUpdate(func() {
		if a.spinnerOps == 0 {
			return
		}
		a.spinnerOps--
		if a.spinnerOps == 0 {
			close(a.spinnerDone)
			a.spinnerDone = nil
			a.Spinner.Reset()
		}
	})
}

func (a *App) ApplyPreferences() {
	applyBorderStyle(a.nerdFontEnabled())
	a.Actions.SetShowIcons(a.nerdFontEnabled())
	a.Status.SetHints(a.hints())
	selected, ok := a.Themes.Get(a.Config.String("theme"))
	if !ok {
		selected = theme.Default()
	}
	a.ColorTheme = selected
	tview.Styles = selected.Styles
	a.Header.SetTextColor(selected.Accent).SetBackgroundColor(selected.Styles.PrimitiveBackgroundColor)
	a.Status.SetTextColor(selected.Highlight).SetBackgroundColor(selected.Styles.PrimitiveBackgroundColor)
	a.Details.SetTextColor(selected.Styles.PrimaryTextColor).SetBackgroundColor(selected.Styles.PrimitiveBackgroundColor)
	a.Dependencies.SetTextColor(selected.Styles.PrimaryTextColor).SetBackgroundColor(selected.Styles.PrimitiveBackgroundColor)
	a.Tree.SetBackgroundColor(selected.Styles.PrimitiveBackgroundColor)
	for _, box := range []*tview.Box{a.Tree.Box, a.Details.Box, a.Dependencies.Box} {
		box.SetBorderColor(selected.Styles.BorderColor).SetTitleColor(selected.Styles.TitleColor)
	}
	if a.activeForm != nil {
		a.styleForm(a.activeForm.Form.focusedForm)
	}
	if a.activeGroupForm != nil {
		a.styleForm(a.activeGroupForm.Form)
	}
	if a.activeEpicGroupForm != nil {
		a.styleForm(a.activeEpicGroupForm.Form)
	}
	if a.activeSettings != nil {
		a.styleForm(a.activeSettings.Form)
		a.styleForm(a.activeSettings.ButtonBar)
		a.activeSettings.formPanel.scrollbars = a.Config.Bool("scrollbars")
	}
	if a.activeSearch != nil {
		a.styleForm(a.activeSearch.Controls)
	}
	if form := a.activeRegressionPlanForm; form != nil {
		a.styleForm(form.Form)
		form.Cases.SetMainTextColor(selected.Styles.PrimaryTextColor).
			SetSelectedTextColor(selected.Styles.PrimitiveBackgroundColor).
			SetBackgroundColor(selected.Styles.PrimitiveBackgroundColor)
		form.Cases.SetBorderColor(selected.Styles.BorderColor).SetTitleColor(selected.Styles.TitleColor)
	}
	if form := a.activeRegressionCaseForm; form != nil {
		a.styleForm(form.Form)
		form.hint.SetTextColor(selected.Muted)
	}
	if screen := a.activeUXBaselineSave; screen != nil {
		a.styleForm(screen.Form)
	}
	a.Tree.SetScrollbars(a.Config.Bool("scrollbars"))
	a.Refresh()
}

func (a *App) styleForm(form *focusedForm) {
	colors := a.ColorTheme
	form.SetBackgroundColor(colors.Styles.PrimitiveBackgroundColor)
	form.SetBorderColor(colors.Styles.BorderColor).SetTitleColor(colors.Styles.TitleColor)
	form.SetLabelColor(colors.Muted).
		SetFieldTextColor(colors.Styles.PrimaryTextColor).
		SetFieldBackgroundColor(colors.Styles.ContrastBackgroundColor).
		SetButtonTextColor(colors.ButtonText).
		SetButtonBackgroundColor(colors.ButtonBackground).
		SetButtonActivatedStyle(tcell.StyleDefault.Foreground(colors.Styles.PrimitiveBackgroundColor).Background(colors.Highlight)).
		SetButtonDisabledStyle(tcell.StyleDefault.Foreground(colors.ButtonDisabledText).Background(colors.ButtonBackground))
}

func semanticText(text string, color tcell.Color) string {
	return "[" + theme.ColorTag(color) + "]" + tview.Escape(text) + "[-]"
}

func (a *App) symbol(kind domain.Kind) string {
	if !a.nerdFontEnabled() {
		return map[domain.Kind]string{
			domain.KindEpic: "E", domain.KindStory: "S", domain.KindTask: "T", domain.KindSubtask: "U", domain.KindBug: "B",
		}[kind]
	}
	return kindIcons[kind]
}

func (a *App) nerdFontEnabled() bool {
	switch a.Config.String("nerdfont") {
	case "always":
		return true
	case "never":
		return false
	default:
		return os.Getenv("NERDFONT") == "1"
	}
}

func (a *App) registerHelpAction() {
	if err := a.Actions.Register(Action{
		ID: ActionHelp, Label: l10n.Tr("action.help"), Keys: []KeyBinding{runeBinding('?')}, Run: func() { a.ShowHelp() },
	}); err != nil {
		panic(err)
	}
}

func (a *App) ShowHelp() *tview.TextView {
	page, _ := a.Pages.GetFrontPage()
	help := tview.NewTextView().SetDynamicColors(true).SetWrap(true)
	help.SetBorder(true)
	help.SetTitle(a.symbolTitle(iconForAction(ActionHelp), l10n.Tr("tui.help")))
	var text strings.Builder
	text.WriteString(l10n.Tr("tui.help_controls") + "\n\n")
	text.WriteString(l10n.Tr("tui.help_navigation") + "\n\n")
	text.WriteString(l10n.Tr("tui.help_actions") + "\n")
	actions := a.Actions.Sorted()
	if page != "main" {
		actions = nil
	}
	for _, action := range actions {
		if action.Available != nil && !action.Available() {
			continue
		}
		names := make([]string, len(action.Keys))
		for index, key := range action.Keys {
			names[index] = keyBindingName(key)
		}
		fmt.Fprintf(&text, "%-28s %-12s %s\n", action.ID, strings.Join(names, "/"), action.Label)
	}
	text.WriteString("\n" + l10n.Tr("tui.help_bindings") + "\n")
	text.WriteString(a.Actions.HintsFor(page))
	help.SetText(text.String())
	help.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape || event.Rune() == '?' {
			a.closeHelp(page)
			return nil
		}
		return event
	})
	a.Pages.AddAndSwitchToPage("help", help, true)
	a.Application.SetFocus(help)
	return help
}

// closeHelp removes the help overlay and returns to the page it was opened
// from, restoring that screen's focus; the main page refocuses the tree.
func (a *App) closeHelp(page string) {
	a.Pages.RemovePage("help")
	if page == "main" || !a.Pages.HasPage(page) {
		a.Pages.SwitchToPage("main")
		a.Application.SetFocus(a.Tree)
		return
	}
	a.Pages.SwitchToPage(page)
	a.focusHelpReturn(page)
}

// focusHelpReturn restores focus behind a help overlay opened from a
// regression screen.
func (a *App) focusHelpReturn(page string) {
	switch page {
	case "regressions":
		if screen := a.activeRegressions; screen != nil {
			a.Application.SetFocus(screen.Table)
		}
	case "regression-plan":
		if screen := a.activeRegressions; screen != nil && screen.viewer != nil {
			a.Application.SetFocus(screen.viewer.TextView)
		}
	case "regression-run":
		if run := a.activeRegressionRun; run != nil {
			a.Application.SetFocus(run.Cases)
		}
	case "regression-run-summary":
		if run := a.activeRegressionRun; run != nil && run.summaryScreen != nil {
			a.Application.SetFocus(run.summaryScreen.Editor)
		}
	case "regression-plan-form":
		if form := a.activeRegressionPlanForm; form != nil {
			a.Application.SetFocus(form.Form)
		}
	case "regression-case-form":
		if form := a.activeRegressionCaseForm; form != nil {
			a.Application.SetFocus(form.Form)
		}
	default:
		a.Application.SetFocus(a.Tree)
	}
}
