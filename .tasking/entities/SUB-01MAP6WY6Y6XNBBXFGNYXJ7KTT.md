---
schema: 1
id: SUB-01MAP6WY6Y6XNBBXFGNYXJ7KTT
kind: subtask
title: Декомпозиция LoadProjectWithCapabilities в internal/storage/project.go
priority: 170
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:50.782089301Z
updated_at: 2026-12-25T09:00:50.782089301Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить LoadProjectWithCapabilities (86 строк, internal/storage/project.go:47) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
