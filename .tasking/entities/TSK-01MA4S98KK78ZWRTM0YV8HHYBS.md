---
schema: 1
id: TSK-01MA4S98KK78ZWRTM0YV8HHYBS
kind: task
title: MCP tasking_analyze_priorities
priority: 300
parent: STO-01MA4S6KBND5RG3QB4NA572A9Y
created_at: 2026-12-18T14:35:49.235295621Z
updated_at: 2026-12-18T15:20:01.381945162Z
completed_at: null
deleted_at: null
---

Зарегистрировать typed read tool с optional id/ancestor_id и фильтрами анализа. Output содержит scope, algorithm version, observations, recommendations со stable IDs/current/suggested/score/reasons и применённые defaults; повторный вызов воспроизводит порядок. Unknown ID, неверные filters и storage errors возвращаются структурированно, stdout остаётся JSON-RPC.
