---
schema: 1
id: TSK-01MA4QC5FGKYAFG6GEZ547RNMZ
kind: task
title: Сценарий контекста выбранной сущности
priority: 700
parent: STO-01MA4Q5N7Z7AXSJDA16RV0H83M
result: 'Добавлен `.tasking/ux/scenarios/agent-entity-context.yaml` (version 1): 7 entities с task/subtask/bug, предками, direct children, dependency и unrelated task. Цель покрывает A для каждого kind, context request с description/stable ID/ancestors/children/dependencies, отсутствие unrelated project content, Tasking MCP configuration, Esc и повторное открытие с тем же контекстом. 8 criteria проверяют описания, dependency/ancestor context, повторное открытие, возврат и entity_count=7. Используется реальный EntityContext через fake из commit 5d543aa; StartUXDriver и Agent тесты проходят на обоих размерах, tasking_validate valid=true. Код: commit 636d7da Add agent entity context UX scenario.'
created_at: 2026-12-18T14:02:27.184740231Z
updated_at: 2026-12-24T21:54:52.4400586Z
completed_at: 2026-12-24T21:54:52.4400586Z
reopened_at: null
deleted_at: null
---

Добавить `agent-entity-context`: `A` на task/subtask/bug передаёт описание, ID, предков, непосредственных детей и зависимости в тестовый ACP-агент. Проверить отсутствие неявного полного проекта, доступный Tasking MCP и сохранение того же контекста после возврата из сессии.
