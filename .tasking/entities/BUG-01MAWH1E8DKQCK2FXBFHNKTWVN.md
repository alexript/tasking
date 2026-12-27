---
schema: 1
id: BUG-01MAWH1E8DKQCK2FXBFHNKTWVN
kind: bug
title: Race в App.rememberSelection при перерисовке TUI
priority: 10
parent: TSK-01MAVE2TVVPBQJWSTJTSSA1QQ1
created_at: 2026-12-27T19:53:30.637836394Z
updated_at: 2026-12-27T19:53:30.637836394Z
completed_at: null
reopened_at: null
deleted_at: null
---

При стандартной проверке `go test -race ./...` обнаружена гонка записи/чтения состояния выбора: запись в TestLogicDiagnosticsFiltersAndReloads через Flex.Draw (internal/tui/logic_diagnostics_test.go:70) конфликтует с чтением в App.rememberSelection.func1 (internal/tui/session.go:95), запущенным через time.AfterFunc. Аналогичная гонка воспроизвелась в TestLogicSourcesScreenReloadReportsOutcome/reloadAndWait; дополнительно статус после исправления источника остался `1 errors` вместо `0 errors`. Остальные пакеты race-прогона прошли. Нужно синхронизировать отложенный rememberSelection с перерисовкой/завершением тестов и устранить связанный нестабильный статус перезагрузки.
