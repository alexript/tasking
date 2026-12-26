---
schema: 1
id: SUB-01MAP6WWRR5QXJRGGC18A8HN6V
kind: subtask
title: Декомпозиция ShowSearch в internal/tui/search.go
priority: 120
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'ShowSearch разбит по идиоме settings.go: newSearchScreen (конструктор), configureQuery, configureFilters (все фильтры + дефолты group/sort из конфигурации + сборка формы), configureResults (таблица результатов), configurePreview, buildLayout, inputCapture (Escape/Tab-навигация, Enter — открытие топ-результата). Поведение и порядок инициализации сохранены. Проверки: gofmt, go test ./... (включая SimulationScreen-тесты поиска internal/tui), go vet ./..., go build . — все пройдены. Коммит: 7f6d82c.'
created_at: 2026-12-25T09:00:49.304271751Z
updated_at: 2026-12-26T22:16:11.229111599Z
completed_at: 2026-12-26T22:16:11.229111599Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить ShowSearch (107 строк, internal/tui/search.go:54) на осмысленные подфункции (по секциям построения UI) с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; SimulationScreen-тесты поиска проходят.
