---
schema: 1
id: SUB-01MAP6WS8HCMA2GBTXV5WY6WRT
kind: subtask
title: Декомпозиция Save и renderReportMarkdown в internal/ux/store.go
priority: 10
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:45.713391749Z
updated_at: 2026-12-25T09:05:48.889351392Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить в internal/ux/store.go функции Save (83 строки, :50) и renderReportMarkdown (95 строк, :697) на осмысленные подфункции с сохранением точного поведения. Один файл — один коммит.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
