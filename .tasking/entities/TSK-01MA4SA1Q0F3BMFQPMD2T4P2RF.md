---
schema: 1
id: TSK-01MA4SA1Q0F3BMFQPMD2T4P2RF
kind: task
title: Сквозной stdio MCP сценарий приоритетов
priority: 800
parent: STO-01MA4S6KEBWFRBE8WNSBZB1SXX
created_at: 2026-12-18T14:36:14.944777269Z
updated_at: 2026-12-18T15:20:01.842082395Z
completed_at: null
deleted_at: null
---

Через реальный stdio client к заново собранному бинарнику выполнить tools/list → analyze по ветви → adjust dry run → повторный анализ без изменений → явный apply → verify get/ready/pick_work → повторный no-op apply → stale conflict. Проверить typed schemas, before/after impact, атомарность и отсутствие логов в stdout.
