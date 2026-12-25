---
schema: 1
id: SUB-01MAP6WVBDHXQEAY7B9SJZAN6C
kind: subtask
title: Декомпозиция materializeUXFixture и NewUXApp в internal/tui/ux_app.go
priority: 80
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:47.853357009Z
updated_at: 2026-12-25T09:00:47.853357009Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить materializeUXFixture (116 строк, internal/tui/ux_app.go:188) и NewUXApp (93 строки, :27) на осмысленные подфункции с сохранением точного поведения. Один файл — один коммит.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
