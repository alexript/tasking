---
schema: 1
id: SUB-01MAP6WWE4XTRD3ZSRX459NMFG
kind: subtask
title: Декомпозиция BuildReferences в internal/ux/references.go
priority: 110
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:48.964513013Z
updated_at: 2026-12-25T09:00:48.964513013Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить BuildReferences (109 строк, internal/ux/references.go:87) на осмысленные подфункции с сохранением точного поведения и детерминированного порядка ссылок.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
