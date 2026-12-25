---
schema: 1
id: SUB-01MAP6WXYN6ZD2QJKQ50546H6D
kind: subtask
title: Декомпозиция parseFlags в internal/cli/main.go
priority: 160
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:50.517115192Z
updated_at: 2026-12-25T09:00:50.517115192Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить parseFlags (89 строк, internal/cli/main.go:160) на осмысленные подфункции (по группам флагов) с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
