---
schema: 1
id: SUB-01MAP6WTQCRC9ER7ZTVBQEDNDJ
kind: subtask
title: Декомпозиция newAppWithDependencies в internal/tui/app.go
priority: 60
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:47.212074912Z
updated_at: 2026-12-25T09:00:47.212074912Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить newAppWithDependencies (123 строки, internal/tui/app.go:165) на осмысленные подфункции (по блокам инициализации) с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
