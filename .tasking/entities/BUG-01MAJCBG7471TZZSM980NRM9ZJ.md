---
schema: 1
id: BUG-01MAJCBG7471TZZSM980NRM9ZJ
kind: bug
title: Декомпозиция не поддерживает сложные subtask
priority: 510
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
created_at: 2026-12-23T21:19:13.124395Z
updated_at: 2026-12-24T07:23:15.046821545Z
completed_at: null
reopened_at: null
deleted_at: null
---

При выборе готовой SUB-01MAHA7WW39NQDTANT0BRGZM2E через tasking_pick_work попытка вызвать tasking_plan_decomposition для разбиения на атомарные части завершилась ошибкой invalid_argument: decomposition planning applies only to tasks, got kind "subtask". При этом workflow требует декомпозировать любую трудоёмкую выбранную задачу, включая subtask. Это блокирует штатную декомпозицию выбранной работы и вынуждает вручную создавать sibling-subtasks и сужать описание исходной сущности. Нужно поддержать планирование/применение декомпозиции для subtask либо предоставить явный штатный сценарий разбиения subtask на sibling-сущности без дублирования.

Логика: subtask не должен иметь подсущностей. При необходимости декомпозиции subtask нужно создавать subtask-и к задаче, к которой был создан декомпозируемый subtask. После декомпозиции, рабиваемый subtask нужно закрыть с резолюцией "декомпозирован".
