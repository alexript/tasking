---
schema: 1
id: SUB-01MANK0G3G52WTJV0RR6B70GJ9
kind: subtask
title: Документировать regression tools и TUI bindings
priority: 890
parent: TSK-01MA4VD0BGPMJ4QNGWRY1Y3F76
depends_on:
    - SUB-01MANK0G3GXCEGA5G15Y7SWZAJ
result: 'docs/mcp-server.md теперь содержит JSON request/response для всех семи regression tools: list, get, create, update, delete, restore и run_record. Примеры покрывают expected_version, canonical Markdown, case IDs, soft delete/restore и append-only outcomes. TUI bindings уже полностью документированы в docs/keyboard-controls.md (g, Insert, e, v/u, case editing, run, Ctrl+S, h/history). Все 36 JSON-блоков валидны. go test ./..., go vet ./... и go build . прошли; coverage 83.7%, check-coverage прошёл. go test -race недоступен на windows/arm64. Коммит dc8bcdc.'
created_at: 2026-12-25T03:13:15.8885493Z
updated_at: 2026-12-25T03:27:14.7478481Z
completed_at: 2026-12-25T03:27:14.7478481Z
reopened_at: null
deleted_at: null
---

Добавить JSON-примеры семи MCP tools, expected versions, мягкое удаление и TUI bindings; выполнить стандартные проверки и coverage.

<!-- tasking-decompose:fingerprint=c7fe222bac2876ca1dbcc518dcc76037fee96b5bde54296cbfd8866767db2e9d:index=1 -->
