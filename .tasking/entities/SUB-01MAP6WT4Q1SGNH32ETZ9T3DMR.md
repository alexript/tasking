---
schema: 1
id: SUB-01MAP6WT4Q1SGNH32ETZ9T3DMR
kind: subtask
title: Декомпозиция stageSubtaskBatch в internal/service/decompose.go
priority: 40
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:46.615881196Z
updated_at: 2026-12-25T09:00:46.615881196Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить stageSubtaskBatch (140 строк, internal/service/decompose.go:131) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
