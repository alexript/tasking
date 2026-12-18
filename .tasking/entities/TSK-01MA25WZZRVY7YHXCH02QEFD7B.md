---
schema: 1
id: TSK-01MA25WZZRVY7YHXCH02QEFD7B
kind: task
title: Реализовать менеджер жизненного цикла UX-сеансов
priority: 41
parent: STO-01MA25S30WEV6RA5Z3PK6ZQRQS
created_at: 2026-12-17T14:18:35.384552122Z
updated_at: 2026-12-18T08:31:14.935349966Z
completed_at: 2026-12-18T08:31:14.935349966Z
deleted_at: null
---

Добавить менеджер UX-сеансов, связывающий internal/ux, TUI-драйвер и MCP Server. Поддерживать один активный сеанс, max_steps, idle timeout, журнал шагов, завершение и очистку при отмене контекста и остановке сервера.

Определить структурированные ошибки для unknown_session, session_active, session_finished, step_limit, invalid_action и tui_failure.

## Критерии готовности
- Нельзя начать второй сеанс или выполнить действие после finish.
- Таймаут и отмена освобождают ресурсы.
- Server.Run завершает активный UX-сеанс.
- Unit и race-тесты покрывают конкурентные вызовы менеджера.
