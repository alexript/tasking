---
schema: 1
id: SUB-01MAP6WYEWM5FA9116PE7DYVS0
kind: subtask
title: Декомпозиция normalizePriorityChangePlan в internal/service/priority_changes.go
priority: 180
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'normalizePriorityChangePlan разбит на builder-структуру priorityChangePlanBuilder: newPriorityChangePlanBuilder (dry-run план + seen), add (валидация: duplicate ID, существование, hidden, отрицательный приоритет, версия; распределение Changes/NoOps), addExplicitChange (id/priority required, version conflict CAS), addRecommendations (индекс byID, dedup recommendation IDs, unknown recommendation, сверка current priority). Порядок проверок, тексты ошибок и финальная сортировка Changes/NoOps сохранены. Проверки: gofmt, go test ./... (включая service), go vet ./..., go build . — все пройдены. Коммит: a7d3c48.'
created_at: 2026-12-25T09:00:51.036397692Z
updated_at: 2026-12-26T22:37:41.798250888Z
completed_at: 2026-12-26T22:37:41.798250888Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить normalizePriorityChangePlan (85 строк, internal/service/priority_changes.go:61) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
