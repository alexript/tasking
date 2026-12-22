---
schema: 1
id: BUG-01MAE8WS3C004VNZ8ZPFJSNJRY
kind: bug
title: 'TUI: даты-рейсы ActionRegistry и DiagnosticsScreen при внешних обновлениях'
priority: 60
parent: TSK-01MAE8WD48G12GXKR7TAMXAZWV
result: 'Исправлено в коммитах 2e73732 + 3791e0a. ActionRegistry переведён на sync.RWMutex: Register/ApplyBindings/SetShowIcons/SetLabel под Lock, Handle/Available/Hints/Bindings/Label/Sorted под RLock со снапшотами (Available()/Run() вызываются вне лока — вложенные мутации из обработчиков действий не дедлочат). Новые методы Label/SetLabel/Sorted заменяют прямые чтения a.Actions.actions в localization.go, presentation.go (Help), ux_snapshot.go (заодно детерминированный порядок bindings по ID) и тестах. Тесты с реальным event loop читают состояние только через QueueUpdateDraw: новый helper uiValue в app_test.go; TestDiagnosticsRefreshEscapeAndCtrlCRealEventLoop (activeDiagnostics/issues), TestDiagnosticsQuitRealEventLoop, TestSearchKeyboardNavigationRealEventLoop (activeSearch, включая объединённое чтение selected+closed). TestExternalConfigReloadUpdatesAgentActions перестроен: queueUpdate отправляет замыкания в buffered-канал, тест-горутина исполняет их (pumpUntil) — все мутации и чтения на одной горутине, teardown сливает канал до и после watcher.Close. Полный go test -race ./... проходит без DATA RACE (ранее 32 блоков рейсов), go test ./..., go vet, go build, coverage 83.4% зелёные; точечный прогон затронутых тестов -count=2/-count=3 чистый.'
created_at: 2026-12-22T07:01:47.244533265Z
updated_at: 2026-12-22T07:17:36.776818967Z
completed_at: 2026-12-22T07:17:36.776818967Z
reopened_at: null
deleted_at: null
---

## Наблюдаемое поведение
`go test -race ./internal/tui/` падает с DATA RACE; полный `go test -race ./...` красный на чистом master (воспроизведено 22.12.2026 на 3239f3a). Обнаружено при выполнении TSK-01MA4RMWK5A5N0JZFQK1MR63TF: race-проверка задачи FindSimilar блокируется чужими рейсами.

## Гонки
1. ActionRegistry: записи из watcher-горутины (consumeWatcher → handleExternal → reloadExternalConfig → ApplyBindings/SetShowIcons, watch.go:83,86; bindings.go:39; actions.go:92) против чтений Hints (actions.go:108,112) из UI-цикла/теста — продовый рейс, тест TestExternalConfigReloadUpdatesAgentActions (watch_test.go:101).
2. App/DiagnosticsScreen: записи ShowDiagnostics/Refresh (diagnostics.go:43,69) против несинхронизированных чтений из goroutine теста (diagnostics_test.go:141,147) — тест TestDiagnosticsRefreshEscapeAndCtrlCRealEventLoop.

## Ожидаемое поведение
Мутации общего состояния TUI из watcher-горутины уходят через QueueUpdateDraw или защищаются мьютексом; тесты читают состояние синхронизированно; `go test -race ./...` зелёный.

## Проверка
Многократный `go test -race ./internal/tui/ -count=5` без DATA RACE; полный -race прогон проходит.
