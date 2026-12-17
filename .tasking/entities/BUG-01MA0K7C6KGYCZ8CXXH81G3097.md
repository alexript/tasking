---
schema: 1
id: BUG-01MA0K7C6KGYCZ8CXXH81G3097
kind: bug
title: Параллельные permission-запросы вытесняют друг друга без ответа
priority: 35
parent: TSK-01MA0JZ2F8KDX0MF3D3H9W4ZHG
created_at: 2026-12-16T23:32:58.1951327Z
updated_at: 2026-12-17T10:49:31.622825502Z
completed_at: 2026-12-17T10:49:31.622825502Z
deleted_at: null
---

tui/agent.go:258-270: обе permission-модалки привязаны к странице "agent-permission"; параллельный запрос заменяет страницу, канал решения первого запроса остаётся незакрытым — goroutine висит до ctx.Done(), агент не получает исход по первому запросу до отмены prompt. Одиночный запрос штатен (тестовый агент).
