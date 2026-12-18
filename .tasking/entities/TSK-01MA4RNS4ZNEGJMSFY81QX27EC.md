---
schema: 1
id: TSK-01MA4RNS4ZNEGJMSFY81QX27EC
kind: task
title: MCP tasking_find_similar
priority: 300
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
created_at: 2026-12-18T14:25:10.815116424Z
updated_at: 2026-12-18T15:19:35.919466858Z
completed_at: null
deleted_at: null
---

Зарегистрировать typed tool с обязательным `id` и фильтрами FindSimilar. Output содержит source entity, candidates с полными краткими entity summary, score, reasons, already_related и стабильный порядок; отдельно возвращать применённые defaults. Неизвестный ID и epic/story дают структурированные ошибки, stdout остаётся JSON-RPC.
