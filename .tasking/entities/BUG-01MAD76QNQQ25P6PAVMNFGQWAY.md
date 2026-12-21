---
schema: 1
id: BUG-01MAD76QNQQ25P6PAVMNFGQWAY
kind: bug
title: 'Windows: временные TUI-тесты периодически не удаляют TempDir'
priority: 70
parent: TSK-01MA4RBTFCR7CS8BQV2SVM5HHV
created_at: 2026-12-21T21:13:01.8796367Z
updated_at: 2026-12-21T21:13:01.8796367Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Наблюдение
При полных `go test ./...` и coverage-прогонах на Windows/arm64 разные TUI-тесты временами завершаются ошибкой очистки `testing.TempDir`: `TempDir RemoveAll cleanup: unlinkat ...: The directory is not empty`. Наблюдено у `TestResourceEditorSaveAndConflictActions`, `TestBlockedWorkShowsDependenciesAndFilters`, `TestHandleExternalResourceEventDoesNotTouchEntityState`. Однократно `TestExternalWatcherReloadsAndPreservesForm` не дождался внешнего обновления; при отдельных и повторных прогонах эти тесты проходят.

## Влияние
Результат полного набора и coverage непредсказуем, требуются повторные запуски, нельзя отличить регрессию от нестабильности тестовой инфраструктуры.

## Что проверить
Жизненный цикл watcher/event loop и временных файлов session state до завершения `TempDir`; воспроизвести с `-count=20` на Windows, при необходимости добавить детерминированное завершение фоновых операций до cleanup.
