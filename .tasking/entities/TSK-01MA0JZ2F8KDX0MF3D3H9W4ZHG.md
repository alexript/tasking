---
schema: 1
id: TSK-01MA0JZ2F8KDX0MF3D3H9W4ZHG
kind: task
title: Организовать очередь параллельных permission-модалок ACP
priority: 35
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:26.0884063Z
updated_at: 2026-12-16T23:28:26.0884063Z
completed_at: null
deleted_at: null
---

internal/tui/agent.go:258-270: обе permission-модалки привязаны к одной странице "agent-permission"; при параллельных запросах второй модал заменяет страницу, канал решения первого никто не закрывает — goroutine запроса висит до ctx.Done(), исход для агента не возвращается. Одиночный запрос штатен. Реализовать очередь запросов (показ по одному, ответ по порядку) или явную отмену вытесненного запроса; тест параллельных permission-запросов.
