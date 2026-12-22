---
schema: 1
id: TSK-01MAE8WD48G12GXKR7TAMXAZWV
kind: task
title: Устранить даты-рейсы TUI при внешних обновлениях конфигурации
priority: 60
parent: STO-01MAC8ZM7Q2WY1S7EC3V37NZ1K
result: 'Выполнено через дочерний BUG-01MAE8WS3C004VNZ8ZPFJSNJRY (коммиты 2e73732 + 3791e0a): ActionRegistry под sync.RWMutex с методами Label/SetLabel/Sorted, тесты с реальным event loop читают состояние через QueueUpdateDraw (helper uiValue), watch-тест перестроен на канал исполнимых замыканий. Полный go test -race ./... зелёный без DATA RACE (ранее 32 блока рейсов), unit/vet/build/coverage 83.4% проходят.'
created_at: 2026-12-22T07:01:34.984047519Z
updated_at: 2026-12-22T07:17:42.525713633Z
completed_at: 2026-12-22T07:17:36.776829268Z
reopened_at: null
deleted_at: null
---

go test -race ./... стабильно падает в internal/tui (воспроизведено 22.12.2026 на чистом HEAD 3239f3a, 27+ WARNING: DATA RACE):

1. Продовый рейс: watcher-горутина мутирует ActionRegistry без синхронизации с UI-горутиной. Цепочка: consumeWatcher → handleExternal (internal/tui/watch.go:20,33) → reloadExternalConfig (watch.go:83,86) → ActionRegistry.ApplyBindings (bindings.go:39) и SetShowIcons (actions.go:92) — на стороне записи; параллельные чтения из UI: ActionRegistry.Hints (actions.go:108,112). ActionRegistry используется footer'ом в цикле отрисовки tview, мутации должны выполняться через QueueUpdateDraw либо под мьютексом.

2. Тестовые несинхронизированные чтения состояния App/DiagnosticsScreen из goroutine теста при живом event loop: TestDiagnosticsRefreshEscapeAndCtrlCRealEventLoop (diagnostics_test.go:141,147 против записей ShowDiagnostics/Refresh в diagnostics.go:43,69) и TestExternalConfigReloadUpdatesAgentActions (watch_test.go:101).

Из-за этого `go test -race ./...` и coverage-прогон в CI красные/нестабильные независимо от содержательных изменений. Нужно: синхронизировать доступ к ActionRegistry (или перенести применение внешних обновлений конфигурации в UI-горутину через QueueUpdateDraw), устранить несинхронизированные чтения в тестах (атомарные снимки/каналы), убедиться что полный -race прогон зелёный.
