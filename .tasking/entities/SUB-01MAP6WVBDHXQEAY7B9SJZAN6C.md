---
schema: 1
id: SUB-01MAP6WVBDHXQEAY7B9SJZAN6C
kind: subtask
title: Декомпозиция materializeUXFixture и NewUXApp в internal/tui/ux_app.go
priority: 80
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'NewUXApp разбит на createUXProject, loadUXFixtureConfig, loadUXFixtureThemes, normalizeUXSession; materializeUXFixture — на структуру uxFixtureMaterializer с фазовыми методами (createEntities, deleteMarkedEntities, completeDoneEntities, setEntityDependencies, verifyEntityStates, applyEntityTimestamps, createDocuments). Порядок создания сущностей, тексты ошибок и поведение сохранены. Проверки: gofmt, go test ./..., go vet ./..., go build . — все пройдены. Коммит: f69d9eb (один файл — один коммит).'
created_at: 2026-12-25T09:00:47.853357009Z
updated_at: 2026-12-26T22:01:22.333151712Z
completed_at: 2026-12-26T22:01:22.333151712Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить materializeUXFixture (116 строк, internal/tui/ux_app.go:188) и NewUXApp (93 строки, :27) на осмысленные подфункции с сохранением точного поведения. Один файл — один коммит.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
