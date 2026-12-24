---
schema: 1
id: TSK-01MA4Q6WM7FDDE4D8EFQN3435A
kind: task
title: Сценарий создания полной иерархии
priority: 600
parent: STO-01MA4Q5MDWXC8THM1SES1WCCV4
result: 'Сценарий create-first-task (v3) расширен до полной иерархии: в пустом fixture создаются epic → story → task → subtask и bug. Критерии проверяют допустимых родителей (entity-form.parent = epic при создании story, task при создании bug), default priority в форме и колонке дерева, стабильные префиксные ID (TSK-, SUB-) в Details при повторном выборе, отображение всех пяти заголовков в дереве и entity_count=5; проверка восстановления после нечислового Priority (20abc → Error: → Backspace-восстановление → Save) сохранена. Подтверждено изолированным UX-запуском newcomer/120x40 (report RPT-01MAM4RT0A8SWWVKHE3KVQ81PF, 55 шагов, 13/13 критериев, goal achieved) с перезаписанным baseline create-first-task. Контракт-тест internal/mcpserver TestHierarchyCriteriaRequireCreatedEntities обновлён под новые критерии (пустой экран не может их удовлетворить). go test ./..., go test -race (mcpserver, ux), go vet, go build — зелёные. Коммит 646b46a, baseline auto-commit 325adcd. Находка FND-000001 (usability, low): стрелки в открытом списке Kind не дают наблюдаемого изменения, Enter выбрал первый вариант (epic) и сбросил родителя; восстановление через type-ahead — если воспроизведётся, оформить отдельным bug.'
created_at: 2026-12-18T13:59:34.279209743Z
updated_at: 2026-12-24T14:15:42.057061009Z
completed_at: 2026-12-24T14:15:42.057061009Z
reopened_at: null
deleted_at: null
---

Развить `create-first-task`: в пустом fixture создать epic → story → task → subtask и bug, проверить допустимые типы, default priority, стабильные ID и отображение всех сущностей в дереве/Details. Сохранить существующую проверку восстановления после нечислового Priority.
