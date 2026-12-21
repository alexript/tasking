---
schema: 1
id: BUG-01MAD76QNQQ25P6PAVMNFGQWAY
kind: bug
title: 'Windows: временные TUI-тесты периодически не удаляют TempDir'
priority: 70
parent: TSK-01MA4RBTFCR7CS8BQV2SVM5HHV
result: 'Повторный go test ./internal/tui -count=10 воспроизвёл TempDir RemoveAll на TestAgentSettingsAddSaveAndRoundTrip. Тестовый harness теперь регистрирует cleanupTestApp для newTestApp и всех New/NewWithOptions reopened/direct экземпляров: cleanup вызывает flushSession, который под sessionMu останавливает time.AfterFunc и сохраняет dirty state до удаления TempDir. Изменены app_test и соответствующие тесты agent_settings/presentation/settings/stage3/tree. После исправления go test ./internal/tui -count=10 полностью прошёл (250.5s); полный go test ./..., vet, build и coverage также зелёные. Общее покрытие 82.9% при минимуме 60%. go test -race недоступен на windows/arm64.'
created_at: 2026-12-21T21:13:01.8796367Z
updated_at: 2026-12-21T23:47:23.1223124Z
completed_at: 2026-12-21T23:47:23.1223124Z
reopened_at: null
deleted_at: null
---

## Наблюдение
При полных `go test ./...` и coverage-прогонах на Windows/arm64 разные TUI-тесты временами завершаются ошибкой очистки `testing.TempDir`: `TempDir RemoveAll cleanup: unlinkat ...: The directory is not empty`. Наблюдено у `TestResourceEditorSaveAndConflictActions`, `TestBlockedWorkShowsDependenciesAndFilters`, `TestHandleExternalResourceEventDoesNotTouchEntityState`. Однократно `TestExternalWatcherReloadsAndPreservesForm` не дождался внешнего обновления; при отдельных и повторных прогонах эти тесты проходят.

## Влияние
Результат полного набора и coverage непредсказуем, требуются повторные запуски, нельзя отличить регрессию от нестабильности тестовой инфраструктуры.

## Что проверить
Жизненный цикл watcher/event loop и временных файлов session state до завершения `TempDir`; воспроизвести с `-count=20` на Windows, при необходимости добавить детерминированное завершение фоновых операций до cleanup.
