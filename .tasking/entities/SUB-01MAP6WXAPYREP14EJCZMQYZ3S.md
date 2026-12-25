---
schema: 1
id: SUB-01MAP6WXAPYREP14EJCZMQYZ3S
kind: subtask
title: Декомпозиция uxCreateTasksTool в internal/mcpserver/ux_create_tasks.go
priority: 140
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:49.87883534Z
updated_at: 2026-12-25T09:00:49.87883534Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить uxCreateTasksTool (93 строки, internal/mcpserver/ux_create_tasks.go:66) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
