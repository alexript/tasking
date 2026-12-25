---
schema: 1
id: SUB-01MAP6WWRR5QXJRGGC18A8HN6V
kind: subtask
title: Декомпозиция ShowSearch в internal/tui/search.go
priority: 120
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:49.304271751Z
updated_at: 2026-12-25T09:00:49.304271751Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить ShowSearch (107 строк, internal/tui/search.go:54) на осмысленные подфункции (по секциям построения UI) с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; SimulationScreen-тесты поиска проходят.
