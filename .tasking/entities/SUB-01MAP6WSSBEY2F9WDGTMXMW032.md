---
schema: 1
id: SUB-01MAP6WSSBEY2F9WDGTMXMW032
kind: subtask
title: Декомпозиция decomposeTaskTool в internal/mcpserver/decompose_tools.go
priority: 30
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:46.251085079Z
updated_at: 2026-12-25T09:00:46.251085079Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить decomposeTaskTool (159 строк, internal/mcpserver/decompose_tools.go:72) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
