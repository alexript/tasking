---
schema: 1
id: TSK-01MA4Q6WSBKY13JBTMEPJRFSMX
kind: task
title: Сценарий перемещения сущностей
priority: 610
parent: STO-01MA4Q5MDWXC8THM1SES1WCCV4
result: 'Добавлен `.tasking/ux/scenarios/move-entity.yaml` (version 1): fixture из 14 сущностей с Source/Target story и task, movable task/subtask/bug, done/deleted parents. Цель покрывает m для трёх перемещений, новые позиции в дереве, неизменные TSK-/SUB-/BUG- ID, Esc без смены parent/дерева, недоступность invalid/done/deleted parents и сохранение данных. 14 observable criteria проверяют формы, target options, отмену, видимость перемещённых сущностей, префиксы ID, entity_count >=14 и main tree. Smoke `UXS-01MAMP1JJ037GQJ4W39BMSD7JM`: fixture материализован с валидными derived states, все 14 entities и criteria получены; корректный finish сохранил `RPT-01MAMP1JJ037GQJ4W39BMSD7JM` без действий (goal_achieved=false намеренно). `tasking_validate`: valid=true. Код: commit 6a0972e Add entity movement UX scenario.'
created_at: 2026-12-18T13:59:34.443305071Z
updated_at: 2026-12-24T18:47:45.0343137Z
completed_at: 2026-12-24T18:47:45.0343137Z
reopened_at: null
deleted_at: null
---

Добавить `move-entity`: переместить task между story, а subtask/bug между task через `m`; проверить новый порядок дерева и неизменные ID. Отдельно проверить отмену выбора и отклонение недопустимого, завершённого или удалённого parent без потери данных.
