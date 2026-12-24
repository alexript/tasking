---
schema: 1
id: TSK-01MA4Q94SR2V3QE1YFV7PRPX0S
kind: task
title: Сценарий редактора зависимостей
priority: 620
parent: STO-01MA4Q5MSAED2VSSC8QDD33X6T
related_to:
    - TSK-01MA4Q94VEGJ32JTNYWMYBC28A
result: 'Добавлен `.tasking/ux/scenarios/dependencies-edit.yaml` (version 1): Work task blocked двумя зависимостями, Existing/Removable dependency и два кандидата разных kind. Цель покрывает D, fuzzy filter, добавление Enter и a, удаление r, навигацию между Candidates/Current, Depends on/Blocks и blocked state после применения, закрытие Esc без дальнейших изменений, повторное открытие и переходы d/b. Учтён фактический UI без Save: изменения применяются сразу и проверяются после закрытия. 11 criteria покрывают editor, кандидатов, добавления, сохранение Existing, blocked, переходы и entity_count=7. Smoke `UXS-01MAMSB1PQ3N8Q68XRECKFPPC0` успешно загрузил fixture и criteria; корректный finish сохранил `RPT-01MAMSB1PQ3N8Q68XRECKFPPC0` без действий. Тесты UX ресурсов на обоих размерах и tasking_validate проходят. Код: commit d259c59 Add dependency editor UX scenario.'
created_at: 2026-12-18T14:00:48.184415655Z
updated_at: 2026-12-24T19:46:03.4815893Z
completed_at: 2026-12-24T19:46:03.4815893Z
reopened_at: null
deleted_at: null
---

Добавить `dependencies-edit`: через `D` отфильтровать кандидатов, добавить зависимость Enter и `a`, удалить через `r`, проверить Depends on/Blocks и состояние после Save. Проверить отмену, навигацию между списками, `d` к зависимости и `b` к блокируемой сущности.
