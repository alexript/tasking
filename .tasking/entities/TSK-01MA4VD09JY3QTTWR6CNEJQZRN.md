---
schema: 1
id: TSK-01MA4VD09JY3QTTWR6CNEJQZRN
kind: task
title: Сквозные MCP и TUI сценарии регрессий
priority: 800
parent: STO-01MA4V97N97WKPB94X0J9DTBBE
created_at: 2026-12-18T15:12:48.946170846Z
updated_at: 2026-12-25T01:53:56.1896805Z
completed_at: 2026-12-25T01:53:56.1896805Z
reopened_at: null
deleted_at: null
---

Через реальный stdio client выполнить create/list/get/update/delete/restore/run_record и проверить typed schemas, canonical Markdown и ошибки. Через `tcell.SimulationScreen` пройти browser → editor → runner → history с клавиатурой/мышью и resize, затем reload и сравнить состояние с MCP; добавить UX-сценарии newcomer/experienced на 120×40 и 80×24.
