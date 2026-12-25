---
schema: 1
id: BUG-01MANDE6DMVPH08FB55HCPGTKA
kind: bug
title: UX loader отклоняет fixture.configuration существующего сценария
priority: 1000
parent: TSK-01MA4VD09JY3QTTWR6CNEJQZRN
result: Дефект относится к долгоживущему MCP-процессу со старой версией бинарника, а не к текущему исходному коду. В актуальном internal/ux Fixture уже содержит Configuration (*FixtureConfiguration) с yaml/json полем configuration, а TestProjectPersonasAndScenarios успешно загрузил все существующие сценарии, включая agent-entity-context; падение теста связано только с ожидаемым списком ID после добавления двух новых regression-сценариев. Изменение schema не требуется. Для новых UX-запусков нужен актуальный бинарник или перезапуск MCP-процесса.
created_at: 2026-12-25T01:35:53.2683182Z
updated_at: 2026-12-25T01:37:18.461204Z
completed_at: 2026-12-25T01:37:18.461204Z
reopened_at: null
deleted_at: null
---

При `tasking_ux_start` с `persona_id=newcomer`, `scenario_id=regression-plan-newcomer`, 120x40 запуск до создания сессии завершился `invalid_argument`: `C:\Workspace\tasking\.tasking\ux\scenarios\agent-entity-context.yaml: fixture.configuration: unknown field`. Поле используется существующим сценарием ACP, но текущий strict schema его не принимает, поэтому заблокирован запуск любых UX-сценариев. Нужно согласовать schema и существующий fixture, добавить регрессионную проверку загрузки всех сценариев и успешный изолированный запуск.
