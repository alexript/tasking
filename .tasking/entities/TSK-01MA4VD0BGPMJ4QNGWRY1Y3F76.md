---
schema: 1
id: TSK-01MA4VD0BGPMJ4QNGWRY1Y3F76
kind: task
title: Документация и проверки регрессионных планов
priority: 900
parent: STO-01MA4V97N97WKPB94X0J9DTBBE
created_at: 2026-12-18T15:12:49.008587075Z
updated_at: 2026-12-25T03:27:14.7478481Z
completed_at: 2026-12-25T03:27:14.7478481Z
reopened_at: null
deleted_at: null
---

Обновить PLAN.md моделью RPL/RRN, schema, правилами outcomes и service boundaries; README.md — TUI bindings и всеми семью MCP tools с JSON-примерами, expected versions и мягким удалением. Выполнить gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и coverage-проверку с приоритетом domain/storage/service/MCP/TUI.
