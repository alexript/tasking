---
schema: 1
id: TSK-01MA0JVVJBW4KH2RZW5XWABX6K
kind: task
title: Подключить watcher внешних изменений к MCP-режиму
priority: 15
parent: STO-01MA0JS0HMXS1A6CCWCXNXVNJ4
created_at: 2026-12-16T23:26:40.7152621Z
updated_at: 2026-12-17T07:41:15.068230187Z
completed_at: 2026-12-17T07:41:15.068230187Z
deleted_at: null
---

PLAN 3.1 требует обнаружения внешних изменений watcher'ом с debounce и перезагрузкой затронутых сущностей. В cmd/tasking/main.go:75-80 режим mcp открывает сервис один раз без WatchProject: internal/mcpserver не вызывает ApplyExternal/Reload (grep по internal/mcpserver и cmd — 0 совпадений в non-test коде). tasking_get/search/ready/tree/pick_work и resources отдают данные из индекса на момент старта; правки через TUI или внешний редактор невидимы до первой MCP-мутации или Validate. Полное доказательство в дочернем баге.
