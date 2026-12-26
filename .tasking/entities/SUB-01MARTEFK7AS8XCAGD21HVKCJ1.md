---
schema: 1
id: SUB-01MARTEFK7AS8XCAGD21HVKCJ1
kind: subtask
title: Аудит tview.Table и финальная валидация пакета tui
priority: 20
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Сделано. Аудит tview.Table: MouseHandler сам по себе selected не вызывает; во всех табличных экранах (search.go:109, ready.go:44, regressions.go:143, regression_history.go:44, regression_run.go:73) используется обёртка MouseTable (internal/tui/mouse.go:34), которая вычисляет строку по координатам клика (CellAt) и передаёт её в activate(row) — устаревшего индекса нет. Финальная валидация после всех правок: go test ./... зелёный; go test -race ./internal/tui/ — единственный failure пресуществующий TestConfirmDeleteButtonsAreSeparatedAndSafeToClick (BUG-01MAQ7F97ESREEPTJA8EWE0CN1); go vet, go build — ок. Коммит 18d8105.'
created_at: 2026-12-26T09:20:57.447104704Z
updated_at: 2026-12-26T09:43:31.481069302Z
completed_at: 2026-12-26T09:43:31.481069302Z
reopened_at: null
deleted_at: null
---

Проверить tview.Table.MouseHandler: колбэки Table (ready.go, regressions.go, regression_history.go, search.go — SetSelectedFunc с row-аргументом) уже используют row; убедиться, что GetSelection() не читается в mouse-пути. Затем полный прогон: go test ./..., go test -race ./internal/tui/ (кроме известной гонки BUG-01MAQ7F97ESREEPTJA8EWE0CN1), go vet, go build.

<!-- tasking-decompose:fingerprint=44a66885a6b5365c0a94a385802aeb7ba073cf45f7f4f01c33c6c98cb3d3f3de:index=4 -->
