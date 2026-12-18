---
schema: 1
id: TSK-01MA4RNSBTY9Z97JW460RMXXF5
kind: task
title: MCP tasking_unlink_related
priority: 400
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
created_at: 2026-12-18T14:25:11.034557758Z
updated_at: 2026-12-18T15:19:36.227522049Z
completed_at: null
deleted_at: null
---

Добавить typed mutation tool с `id`, `related_id` и optional expected_version, removed=true/false и актуальным списком relations после операции. Удаление касается только связи, сущности и dependencies не меняются; повторный Unlink безопасен, ошибки валидации/version conflict не изменяют Markdown.
