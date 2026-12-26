---
schema: 1
id: SUB-01MARTEFK7Y8Y6T034GP8PD61H
kind: subtask
title: Исправить stale currentItem в UX-экранах (relations, resources, baseline save)
priority: 25
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Сделано в коммите 18d8105: ux_resources.go (summaryAt + previewAt/OpenAt), ux_relations.go (entryAt + previewAt/openAt), ux_baseline_save.go (reportAt + previewAt), ux_compare.go (reportAt + previewAt) — колбэки списков передают индекс; обёртки selected()/preview()/OpenSelected() сохранены для клавиатурных путей. Идентичный паттерн с documents/trash, покрытый mouse-тестами того же класса; полный go test ./... и go test -race ./internal/tui/ зелёные (кроме известной гонки BUG-01MAQ7F97ESREEPTJA8EWE0CN1).'
created_at: 2026-12-26T09:20:57.447104704Z
updated_at: 2026-12-26T09:42:43.164545229Z
completed_at: 2026-12-26T09:42:43.164545229Z
reopened_at: null
deleted_at: null
---

internal/tui/ux_relations.go:46, ux_resources.go:56 (OpenSelected), ux_baseline_save.go:74 (выбор baseline) — аналогичный паттерн. Исправить передачей индекса + тесты.

<!-- tasking-decompose:fingerprint=44a66885a6b5365c0a94a385802aeb7ba073cf45f7f4f01c33c6c98cb3d3f3de:index=2 -->
