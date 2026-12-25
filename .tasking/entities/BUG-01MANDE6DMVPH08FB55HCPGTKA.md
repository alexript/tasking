---
schema: 1
id: BUG-01MANDE6DMVPH08FB55HCPGTKA
kind: bug
title: UX loader отклоняет fixture.configuration существующего сценария
priority: 1000
parent: TSK-01MA4VD09JY3QTTWR6CNEJQZRN
created_at: 2026-12-25T01:35:53.2683182Z
updated_at: 2026-12-25T01:35:53.2683182Z
completed_at: null
reopened_at: null
deleted_at: null
---

При `tasking_ux_start` с `persona_id=newcomer`, `scenario_id=regression-plan-newcomer`, 120x40 запуск до создания сессии завершился `invalid_argument`: `C:\Workspace\tasking\.tasking\ux\scenarios\agent-entity-context.yaml: fixture.configuration: unknown field`. Поле используется существующим сценарием ACP, но текущий strict schema его не принимает, поэтому заблокирован запуск любых UX-сценариев. Нужно согласовать schema и существующий fixture, добавить регрессионную проверку загрузки всех сценариев и успешный изолированный запуск.
