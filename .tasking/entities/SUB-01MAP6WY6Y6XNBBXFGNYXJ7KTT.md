---
schema: 1
id: SUB-01MAP6WY6Y6XNBBXFGNYXJ7KTT
kind: subtask
title: Декомпозиция LoadProjectWithCapabilities в internal/storage/project.go
priority: 170
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'LoadProjectWithCapabilities разбит на: openEntitiesDirectory (cleanDirectory + ReadDir + ErrNotInitialized), newProject (инициализация всех индексов), loadEntityFiles (парсинг файлов сущностей: parse/compatibility/invalid_filename/duplicate_id issues + заполнение Entities/Versions), validateLoadedEntities (кросс-валидация только при отсутствии Compatibility), sortProjectIssues (path, code, message). Загрузка документов/планов/ранов и buildRegressionIndexes уже были методами — порядок их вызова сохранён. Проверки: gofmt, go test ./... (включая storage), go vet ./..., go build . — все пройдены. Коммит: b96b0a4.'
created_at: 2026-12-25T09:00:50.782089301Z
updated_at: 2026-12-26T22:34:37.14393534Z
completed_at: 2026-12-26T22:34:37.14393534Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить LoadProjectWithCapabilities (86 строк, internal/storage/project.go:47) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
