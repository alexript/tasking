---
schema: 1
id: TSK-01MA0799A636BTRXQ3KGV2M4VM
kind: task
title: Добавить поисковые фильтры по датам в TUI и MCP
priority: 20
parent: STO-01MA076RGA19AQZ0R8HXAZB624
created_at: 2026-12-16T20:04:17.862845377Z
updated_at: 2026-12-16T21:43:41.4336105Z
completed_at: 2026-12-16T21:43:41.4336105Z
deleted_at: null
---

В query.Filter уже есть Created, Updated и Completed (internal/query/filter.go), но PLAN.md 5.3 требует доступность этих фильтров пользователю и агенту. SearchInput MCP и экран internal/tui/search.go их не передают.

Добавить диапазоны дат создания, изменения и завершения в tasking_search с типизированной JSON Schema и на экран поиска TUI. Проверить RFC3339, границы диапазона, сущности без completed_at, ошибки некорректного ввода и совместную работу с остальными фильтрами. Обновить README.
