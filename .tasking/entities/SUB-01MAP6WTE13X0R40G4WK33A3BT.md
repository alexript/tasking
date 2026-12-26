---
schema: 1
id: SUB-01MAP6WTE13X0R40G4WK33A3BT
kind: subtask
title: Декомпозиция AnalyzePriorities в internal/query/priority_analysis.go
priority: 50
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'Декомпозиция выполнена (коммит 8ab4f4b). AnalyzePriorities разбит на: validatePriorityAnalysisOptions (валидация с исходным порядком ошибок: kinds → min_score → limit → id/ancestor), priorityAnalysisTargets (выбор целей по id/ancestor/все с фильтром kinds и состояний), priorityAnalysisObservations (сбор + детерминированная сортировка наблюдений), priorityAnalysisRecommendations (4 источника рекомендаций) и filterAndRankRecommendations (фильтр по min_score, сортировка, truncate по limit). Поведение и порядок рекомендаций сохранены. Проверки: gofmt — чисто, go test ./... — ок, go vet ./... — ок, go build . — ок.'
created_at: 2026-12-25T09:00:46.9136977Z
updated_at: 2026-12-26T20:02:59.105180166Z
completed_at: 2026-12-26T20:02:59.105180166Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить AnalyzePriorities (124 строки, internal/query/priority_analysis.go:95) на осмысленные подфункции с сохранением точного поведения и детерминированного порядка рекомендаций.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
