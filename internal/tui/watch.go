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
					a.activeDocument.SetText(renderMarkdown(document.Content, textViewWidth(a.activeDocument), a.ColorTheme))
				}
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
