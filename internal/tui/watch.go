package tui

import (
	"context"
	"time"

	"github.com/alexript/tasking/internal/l10n"
	"github.com/alexript/tasking/internal/service"
	"github.com/alexript/tasking/internal/storage"
	"github.com/rivo/tview"
)

func (a *App) consumeWatcher(watcher *storage.Watcher) {
	for event := range watcher.Events() {
		a.handleExternal(event)
	}
}

func (a *App) handleExternal(event storage.WatchEvent) {
	a.queueUpdate(func() {
		if storage.IsRegressionPlanWatchEvent(event) || storage.IsRegressionRunWatchEvent(event) {
			if event.Err != nil {
				a.setError(event.Err)
				return
			}
			a.Service.ApplyExternal(event)
			a.notifyExternalRegressionPlanForm(event)
			a.refreshExternalRegressions(event)
			return
		}
		if storage.IsResourceWatchEvent(event) {
			a.handleExternalResource(event)
			return
		}
		if event.Err != nil {
			a.setError(event.Err)
			if a.activeDiagnostics != nil {
				a.activeDiagnostics.Refresh()
			}
			return
		}
		if storage.IsConfigWatchEvent(event) {
			a.reloadExternalConfig()
			return
		}
		a.Service.ApplyExternal(event)
		if storage.IsDocumentWatchEvent(event) {
			if a.activeDocuments != nil {
				a.activeDocuments.Refresh()
			}
			if a.activeDocument != nil {
				if document, err := a.Service.GetDocument(a.activeDocumentID); err == nil {
					a.activeDocument.SetTitle(a.symbolTitle(iconForAction(ActionDocuments), l10n.Tr("tui.document", tview.Escape(document.Title))))
					a.activeDocument.SetText(renderMarkdown(document.Content, textViewWidth(a.activeDocument.TextView), a.ColorTheme))
				}
			}
			if a.selected != "" {
				a.Select(a.selected)
			}
			return
		}
		id := storage.WatchEventID(event)
		if event.Removed {
			a.Index.Remove(id)
		} else if entity, err := a.Service.Get(id); err == nil {
			a.Index.Apply(entity)
		} else {
			a.Index.Remove(id)
		}
		a.refresh(false)
		if a.activeDiagnostics != nil {
			a.activeDiagnostics.Refresh()
		}
		if a.activeReady != nil {
			a.activeReady.Refresh()
		}
		if a.activeForm != nil {
			a.Status.SetText(l10n.Tr("tui.external_reloaded"))
		}
	})
}

func (a *App) reloadExternalConfig() {
	options := a.configOptions
	options.ProjectRoot = a.Service.Root()
	loaded, err := a.loadConfig(options)
	if err != nil {
		a.setError(err)
		return
	}
	if err := a.Service.ApplyConfig(loaded); err != nil {
		a.setError(err)
		return
	}
	a.Config = loaded
	if err := a.applyConfiguredKeys(); err != nil {
		a.setError(err)
	}
	a.ApplyPreferences()
	if a.activeReady != nil {
		a.activeReady.Refresh()
	}
}

func (a *App) handleExternalResource(event storage.WatchEvent) {
	if event.Err != nil {
		a.setError(event.Err)
		return
	}
}

// notifyExternalRegressionPlanForm warns an open editing form that the plan
// it edits changed externally. The fields keep the unsaved input instead of
// reloading, so the stale version surfaces later as a save conflict.
func (a *App) notifyExternalRegressionPlanForm(event storage.WatchEvent) {
	if !storage.IsRegressionPlanWatchEvent(event) {
		return
	}
	form := a.activeRegressionPlanForm
	if form == nil || form.creating || storage.WatchEventRegressionPlanID(event) != form.planID {
		return
	}
	a.Status.SetTextColor(a.ColorTheme.Highlight)
	a.Status.SetText(l10n.Tr("tui.regression_plan_external_change"))
}

// refreshExternalRegressions updates open regression screens after an
// external plan or run write so the browser, preview, and plan viewer follow
// the stored files without a manual refresh.
func (a *App) refreshExternalRegressions(event storage.WatchEvent) {
	if storage.IsRegressionPlanWatchEvent(event) {
		a.refreshExternalRegressionPlan(event)
		return
	}
	a.refreshExternalRegressionRun(event)
}

// refreshExternalRegressionPlan refreshes the open regression browser when the
// written plan belongs to its entity and follows the updated plan in the
// viewer. A soft-deleted plan keeps the viewer and run screen open but
// switches them to read-only; a physically removed plan closes them.
func (a *App) refreshExternalRegressionPlan(event storage.WatchEvent) {
	screen := a.activeRegressions
	if screen == nil {
		return
	}
	id := storage.WatchEventRegressionPlanID(event)
	plan := event.RegressionPlan
	if plan != nil && plan.DeletedAt != nil {
		if plan.EntityID == screen.entityID {
			screen.Refresh()
		}
		if screen.viewerPlan != nil && screen.viewerPlan.ID == id {
			a.refreshRegressionViewer(id)
		}
		if run := a.activeRegressionRun; run != nil && run.plan.ID == id {
			run.markDeleted()
		}
		return
	}
	if event.Removed {
		if screen.viewerPlan != nil && screen.viewerPlan.ID == id {
			if run := a.activeRegressionRun; run != nil && run.plan.ID == id {
				run.close()
			}
			a.closeRegressionPlan()
		}
		if screen.planIndex(id) >= 0 {
			screen.Refresh()
		}
		return
	}
	if plan != nil && plan.EntityID == screen.entityID {
		screen.Refresh()
	}
	if screen.viewerPlan != nil && screen.viewerPlan.ID == id {
		a.refreshRegressionViewer(id)
	}
	if run := a.activeRegressionRun; run != nil && run.plan.ID == id && plan != nil {
		run.syncPlanState(plan.DeletedAt != nil)
	}
}

// refreshExternalRegressionRun refreshes the open regression browser after a
// run write so the outcome column and preview reflect the latest run; the open
// run history follows the new append-only record.
func (a *App) refreshExternalRegressionRun(event storage.WatchEvent) {
	screen := a.activeRegressions
	if screen == nil {
		return
	}
	run := event.RegressionRun
	if run != nil && screen.planIndex(run.PlanID) < 0 {
		return
	}
	screen.Refresh()
	if run != nil {
		if history := a.activeRegressionHistory; history != nil && history.plan.ID == run.PlanID {
			history.Refresh()
		}
	}
}

func (a *App) runWatcher() (*storage.Watcher, error) {
	watcher, err := storage.WatchProjectOptions(context.Background(), a.Service.Root(), storage.WatchOptions{
		Debounce:     100 * time.Millisecond,
		ResourceDirs: service.ManagedUXResourceRoots(),
	})
	if err != nil {
		return nil, err
	}
	go a.consumeWatcher(watcher)
	return watcher, nil
}
