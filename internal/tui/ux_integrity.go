package tui

import (
	"strings"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/ux"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// showSaveWarningsConfirm presents the reference-integrity warnings of the
// pending save before anything is written; saving continues only after
// confirmation, and cancelling keeps the form open with the input intact.
func showSaveWarningsConfirm(app *App, page string, issues []ux.ResourceIssue, save func(), cancel func()) {
	var text strings.Builder
	text.WriteString(strings.TrimSpace(l10n.Tr("tui.resource_reference_warnings")))
	for _, issue := range issues {
		text.WriteString("\n· " + issue.String())
	}
	modal := tview.NewModal().SetText(text.String()).
		AddButtons([]string{l10n.Tr("tui.save"), l10n.Tr("tui.cancel")})
	modal.SetDoneFunc(func(buttonIndex int, _ string) {
		app.Pages.RemovePage(page)
		if buttonIndex == 0 {
			save()
			return
		}
		if cancel != nil {
			cancel()
		}
	})
	modal.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			app.Pages.RemovePage(page)
			if cancel != nil {
				cancel()
			}
			return nil
		}
		return event
	})
	app.Pages.AddAndSwitchToPage(page, modal, true)
	app.Application.SetFocus(modal)
}

// uxReferenceWarnings returns the pre-save reference warnings of the resource,
// empty for non-referenced kinds and for unparseable content, which the
// regular validation already rejects.
func uxReferenceWarnings(app *App, path string, content []byte) []ux.ResourceIssue {
	return filterWarningIssues(app.Service.UXReferenceIssues(path, content))
}

// uxArchiveWarnings returns the consequences of archiving the resource, empty
// when nothing references it.
func uxArchiveWarnings(app *App, path string) []ux.ResourceIssue {
	return filterWarningIssues(app.Service.UXArchiveIssues(path))
}
