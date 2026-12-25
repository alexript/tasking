---
schema: 1
id: SUB-01MAP6WYEWM5FA9116PE7DYVS0
kind: subtask
title: Декомпозиция normalizePriorityChangePlan в internal/service/priority_changes.go
priority: 180
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:51.036397692Z
updated_at: 2026-12-25T09:00:51.036397692Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить normalizePriorityChangePlan (85 строк, internal/service/priority_changes.go:61) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
