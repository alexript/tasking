---
schema: 1
id: TSK-01MA25X038YA8VYWQPRXDCWV36
kind: task
title: Добавить MCP tools tasking_ux_observe и tasking_ux_finish
priority: 43
parent: STO-01MA25S30WEV6RA5Z3PK6ZQRQS
created_at: 2026-12-17T14:18:35.496248559Z
updated_at: 2026-12-18T08:56:21.33178998Z
completed_at: 2026-12-18T08:56:21.33178998Z
deleted_at: null
---

observe принимает session_id, category, severity, expected, actual, impact, control_id и suggestion, автоматически присоединяя текущий экран и последние действия. finish принимает summary и goal_achieved, завершает драйвер и сохраняет отчёт.

Вернуть report_id, пути к JSON/Markdown, находки, счётчики и причину завершения. Проверять критерии успеха сценария и фиксировать непройденные критерии.

## Критерии готовности
- Наблюдение нельзя сохранить без ожидания, факта и влияния.
- Отчёт содержит полный путь от цели до каждой находки.
- Повторный finish не дублирует отчёт и не оставляет активный драйвер.
