---
schema: 1
id: SUB-01MAP6WTE13X0R40G4WK33A3BT
kind: subtask
title: Декомпозиция AnalyzePriorities в internal/query/priority_analysis.go
priority: 50
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:46.9136977Z
updated_at: 2026-12-25T09:00:46.9136977Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить AnalyzePriorities (124 строки, internal/query/priority_analysis.go:95) на осмысленные подфункции с сохранением точного поведения и детерминированного порядка рекомендаций.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
