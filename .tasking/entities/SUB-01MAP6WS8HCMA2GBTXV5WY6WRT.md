---
schema: 1
id: SUB-01MAP6WS8HCMA2GBTXV5WY6WRT
kind: subtask
title: Декомпозиция Save и renderReportMarkdown в internal/ux/store.go
priority: 10
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'Save (83→~50 строк): вынесен buildReportFiles — каноникализация, snapshot-артефакты, encode steps/events, addArtifactEvidence, повторная валидация, сборка map файлов и marshal report.json. renderReportMarkdown (95→14 строк): разбит на секционные helpers renderReportMarkdownHeader/Criteria/Steps/Findings/Events/Evidence; порядок и содержимое вывода байт-в-байт прежние. Уточнение списка через go/ast: вместо ошибочно измеренного scanJSONValue реальная 24-я функция — renderReportMarkdown (95 строк). Проверки: gofmt, go vet, go build, go test ./... — зелёные. Коммит: 2b4af30 refactor(ux): split Save and report markdown rendering into helpers'
created_at: 2026-12-25T09:00:45.713391749Z
updated_at: 2026-12-25T09:06:03.514739492Z
completed_at: 2026-12-25T09:06:03.514739492Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить в internal/ux/store.go функции Save (83 строки, :50) и renderReportMarkdown (95 строк, :697) на осмысленные подфункции с сохранением точного поведения. Один файл — один коммит.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
