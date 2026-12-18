---
schema: 1
id: TSK-01MA25X01SD7899E4GYS7FQVKZ
kind: task
title: Добавить MCP tools tasking_ux_start и tasking_ux_action
priority: 42
parent: STO-01MA25S30WEV6RA5Z3PK6ZQRQS
created_at: 2026-12-17T14:18:35.449597408Z
updated_at: 2026-12-18T08:41:19.810642582Z
completed_at: 2026-12-18T08:41:19.810642582Z
deleted_at: null
---

Создать internal/mcpserver/ux_tools.go с типизированными схемами. start принимает persona_id, scenario_id, width, height и max_steps, возвращает session_id, цель, критерии успеха и первый снимок. action принимает session_id, expectation и ровно одно действие key/text/click/resize.

action возвращает номер шага, новый снимок, изменения состояния и признак достижения лимита. Зарегистрировать tools в mcpserver.Server.

## Критерии готовности
- JSON Schema отражает допустимые поля и ограничения.
- Неопределённые и множественные действия отклоняются.
- Каждый вызов записывает ожидание, действие и доказательства в action log.
