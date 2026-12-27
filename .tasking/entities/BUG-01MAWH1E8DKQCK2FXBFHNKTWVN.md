---
schema: 1
id: BUG-01MAWH1E8DKQCK2FXBFHNKTWVN
kind: bug
title: Race в App.rememberSelection при перерисовке TUI
priority: 10
parent: TSK-01MAVE2TVVPBQJWSTJTSSA1QQ1
result: 'Исправлено: rememberSelection захватывает queueUpdate при создании таймера, поэтому отложенный flushSession не читает заменённое поле и не попадает в очередь другой операции. Добавлен регрессионный TestSessionSaveKeepsScheduledUpdateQueue. Связанный преждевременный сигнал готовности перезагрузки устранён: TestLogicDiagnosticsFiltersAndReloads и TestLogicSourcesScreenReloadReportsOutcome прошли 10 повторов под race. Коммит 5b30586 (`fix(tui): keep session timer queue stable`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T19:53:30.637836394Z
updated_at: 2026-12-27T20:02:36.309772064Z
completed_at: 2026-12-27T20:02:36.309772064Z
reopened_at: null
deleted_at: null
---

При стандартной проверке `go test -race ./...` обнаружена гонка записи/чтения состояния выбора: запись в TestLogicDiagnosticsFiltersAndReloads через Flex.Draw (internal/tui/logic_diagnostics_test.go:70) конфликтует с чтением в App.rememberSelection.func1 (internal/tui/session.go:95), запущенным через time.AfterFunc. Аналогичная гонка воспроизвелась в TestLogicSourcesScreenReloadReportsOutcome/reloadAndWait; дополнительно статус после исправления источника остался `1 errors` вместо `0 errors`. Остальные пакеты race-прогона прошли. Нужно синхронизировать отложенный rememberSelection с перерисовкой/завершением тестов и устранить связанный нестабильный статус перезагрузки.
