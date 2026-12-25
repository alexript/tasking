---
schema: 1
id: SUB-01MAP6WX1M239YYH037JB37DRY
kind: subtask
title: Декомпозиция PickWork в internal/query/work.go
priority: 130
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:49.588190645Z
updated_at: 2026-12-25T09:00:49.588190645Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить PickWork (98 строк, internal/query/work.go:63) на осмысленные подфункции с сохранением точного поведения и детерминированного ранжирования.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
