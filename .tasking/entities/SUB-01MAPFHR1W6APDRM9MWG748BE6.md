---
schema: 1
id: SUB-01MAPFHR1W6APDRM9MWG748BE6
kind: subtask
title: 'Baselines операций сущностей: complete/delete/move/dependencies (6 сценариев)'
priority: 20
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T11:32:01.21265884Z
updated_at: 2026-12-25T12:49:26.517119158Z
completed_at: null
reopened_at: null
deleted_at: 2026-12-25T12:49:26.517119158Z
---

## Что сделать

Прогнать и сохранить baselines (persona newcomer, 120x40) для основных операций сущностей:

- complete-reopen-hierarchy
- delete-confirm-cancel
- move-entity
- dependencies-edit
- dependencies-validation
- dependency-readiness

Для каждого: tasking_ux_start → довести сценарий до finished → tasking_ux_save_baseline → коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
