---
schema: 1
id: TSK-01MA25YJ07RYG5YJN99KK0N0DD
kind: task
title: Добавить tasking_ux_create_tasks с dry_run и дедупликацией
priority: 62
parent: STO-01MA25S37XFTJPV45VVVJERFJC
created_at: 2026-12-17T14:19:26.599996995Z
updated_at: 2026-12-18T11:12:05.734160507Z
completed_at: 2026-12-18T11:12:05.734160507Z
deleted_at: null
---

Реализовать типизированный MCP tool с report_id, обязательным parent_id, min_severity, dry_run по умолчанию true и необязательным priority. Отбирать находки, строить черновики bug и возвращать planned, duplicates, created, skipped и conflicts.

При dry_run=false создавать сущности только через service.Create с соблюдением доменной иерархии. По умолчанию использовать default_priority.bug.

## Критерии готовности
- dry_run не изменяет хранилище.
- Повторный запуск не создаёт дубликаты.
- Созданные баги имеют указанного родителя и проходят доменную валидацию.
- Частичная ошибка создания возвращает понятный результат без потери отчёта.
