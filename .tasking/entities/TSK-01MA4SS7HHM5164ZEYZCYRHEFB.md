---
schema: 1
id: TSK-01MA4SS7HHM5164ZEYZCYRHEFB
kind: task
title: Документация и проверки декомпозиции
priority: 900
parent: STO-01MA4RJVAM2KD4FRC6PYYXWC3D
created_at: 2026-12-18T14:44:32.433641575Z
updated_at: 2026-12-25T03:12:35.28Z
completed_at: 2026-12-25T03:12:35.28Z
reopened_at: null
deleted_at: null
---

Обновить PLAN.md эвристиками complexity, форматом plan/fingerprint, ограничениями planner и атомарным apply; README.md — тремя tools, JSON-примерами, dry run и отличием оценки описания от календарной трудоёмкости. Выполнить gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверку с приоритетом query/service/storage/MCP protocol.
