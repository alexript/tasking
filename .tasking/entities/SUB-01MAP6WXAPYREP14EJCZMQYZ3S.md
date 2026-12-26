---
schema: 1
id: SUB-01MAP6WXAPYREP14EJCZMQYZ3S
kind: subtask
title: Декомпозиция uxCreateTasksTool в internal/mcpserver/ux_create_tasks.go
priority: 140
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'uxCreateTasksTool разбит на структуру-планировщик uxTaskCreator: newUXTaskCreator (dry-run по умолчанию true, инициализация output/seen/reopened/entities), planFindings + planFinding (классификация finding: below_min_severity, duplicate/conflict по fingerprint, duplicate по seen, draft + создание через CreateWithReopen), bugDraft + bugPriority (приоритет из входа или default_priority.bug), collectReopened (загрузка переоткрытых родителей по возрастанию ID). Поведение дедупликации, dry-run, конфликтов и порядок вывода сохранены. Проверки: gofmt, go test ./... (включая mcpserver), go vet ./..., go build . — все пройдены. Коммит: 9851a5e.'
created_at: 2026-12-25T09:00:49.87883534Z
updated_at: 2026-12-26T22:22:30.993695032Z
completed_at: 2026-12-26T22:22:30.993695032Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить uxCreateTasksTool (93 строки, internal/mcpserver/ux_create_tasks.go:66) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
