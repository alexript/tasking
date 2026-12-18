---
schema: 1
id: TSK-01MA4SR645898NXGWTBJYAGNFP
kind: task
title: MCP tasking_plan_decomposition
priority: 300
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
created_at: 2026-12-18T14:43:58.213099582Z
updated_at: 2026-12-18T15:19:36.483821367Z
completed_at: null
deleted_at: null
---

Добавить read-only typed tool по `id` активной task и optional уточнению агента. Локальный planner выделяет самостоятельные результаты из описания и формирует упорядоченные subtask drafts с title/description, optional priority и dependencies по индексам, сохраняя исходный смысл без выдуманных требований. Output включает stable plan fingerprint, source entity version, complexity signals, warnings и существующих детей; неоднозначный текст возвращает запрос уточнения вместо автоматического плана.
