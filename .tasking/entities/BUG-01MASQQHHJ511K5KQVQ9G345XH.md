---
schema: 1
id: BUG-01MASQQHHJ511K5KQVQ9G345XH
kind: bug
title: UX-сессия, остановленная через q в TUI, остаётся session_active и блокирует новые сессии до перезапуска MCP
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-26T17:52:43.058490047Z
updated_at: 2026-12-26T17:52:43.058490047Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема (обнаружено при диагностике BUG-01MASKW380B0RGTQHN8FJCZ9N3, 2026-12-26)

В UX-сессии нажатие `q` на не-main странице останавливает TUI-приложение (handleKey → Application.Stop). После этого:

- tasking_ux_finish для такой сессии возвращает ошибку `tui_failure: UX application stopped` и не завершает сессию;
- сессия продолжает числиться активной в SessionManager — tasking_ux_start отклоняет новые сессии ошибкой `session_active` (повторялось многократно в течение ~10 минут);
- новые UX-сессии в этом процессе MCP-сервера невозможны до перезапуска сервера.

## Что сделать

- При обнаружении остановленного приложения (tui_failure по причине остановки) сессия должна сниматься с учёта (завершаться как failed/dead), а не оставаться session_active.
- Либо: запретить/не пропускать `q`-quit в UX-режиме (в сессиях quit должен обрабатываться как обычное действие, а не убивать драйвер).

## Воспроизведение

1. tasking_ux_start (любой сценарий).
2. tasking_ux_action key `q`.
3. Попытка tasking_ux_finish → tui_failure; попытка tasking_ux_start → session_active.
