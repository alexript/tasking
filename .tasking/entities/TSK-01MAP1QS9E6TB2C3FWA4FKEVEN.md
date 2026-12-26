---
schema: 1
id: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
kind: task
title: Декомпозиция длинных функций (80+ строк, 24 шт.)
priority: 30
parent: STO-01MAP1NXYCRJQR52F5H8DKVN56
depends_on:
    - TSK-01MAP1PZC8R2CBRYYPGNXR2EYF
created_at: 2026-12-25T07:30:39.022650624Z
updated_at: 2026-12-26T22:43:49.038635291Z
completed_at: 2026-12-26T22:43:49.038635291Z
reopened_at: null
deleted_at: null
---

## Проблема

Анализ выявил 24 функции длиной 80+ строк. Крупнейшие: ShowSettings (internal/tui/settings.go:150, 167 строк), decomposeTaskTool (internal/mcpserver/decompose_tools.go:72, 158), stageSubtaskBatch (internal/service/decompose.go:131, 139), AnalyzePriorities (internal/query/priority_analysis.go:95, 123), newAppWithDependencies (internal/tui/app.go:165, 122), ShowRegressionRun (internal/tui/regression_run.go:41, 119), Report.Validate (internal/ux/types.go:947, 115), materializeUXFixture (internal/tui/ux_app.go:188, 115), StartUXDriver (internal/tui/ux_driver.go:69, 113), BuildReferences (internal/ux/references.go:87, 111), ShowSearch (internal/tui/search.go:54, 106).

## Что сделать

- Разбить каждую функцию на осмысленные подфункции (по блокам инициализации, ветвлениям, построению UI-секций) с сохранением точного поведения.
- Идти файл за файлом, не смешивая несколько файлов в одном коммите.
- Для Report.Validate сначала выполнить задачу на хелперы валидации UX-моделей — она сократит функцию естественным образом.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build . после каждого файла.
