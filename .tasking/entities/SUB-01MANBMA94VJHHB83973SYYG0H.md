---
schema: 1
id: SUB-01MANBMA94VJHHB83973SYYG0H
kind: subtask
title: Добавить stdio MCP сценарий регрессионных планов
priority: 800
parent: TSK-01MA4VD09JY3QTTWR6CNEJQZRN
result: Добавлен TestRegressionToolsStdioEndToEnd через заново собранный бинарник и реальный stdio client. Проверены typed schemas всех 7 tools, create/list/get/update/delete/restore/run_record, сохранение case IDs, canonical Markdown на диске, история и latest run, no-op delete, version_conflict, invalid_argument и not_found. Полный go test ./..., go vet ./... и go build . прошли. Коммит b4461a1.
created_at: 2026-12-25T01:04:16.6768983Z
updated_at: 2026-12-25T01:17:16.4637137Z
completed_at: 2026-12-25T01:17:16.4637137Z
reopened_at: null
deleted_at: null
---

Через реальный stdio client выполнить create/list/get/update/delete/restore/run_record и проверить typed schemas, canonical Markdown и структурированные ошибки.

<!-- tasking-decompose:fingerprint=72885527b08b4c2704918dd04c40a66cd2e732f59c6b7c9093b1cad9c4fe1fa1:index=0 -->
