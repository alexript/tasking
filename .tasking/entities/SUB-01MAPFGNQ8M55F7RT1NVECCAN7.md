---
schema: 1
id: SUB-01MAPFGNQ8M55F7RT1NVECCAN7
kind: subtask
title: 'Baselines ядра MVP: find-and-edit-task, change-theme'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T11:31:26.056176851Z
updated_at: 2026-12-25T11:31:26.056176851Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Прогнать и сохранить baselines (persona newcomer, 120x40) для ядра MVP:

- find-and-edit-task
- change-theme

Для каждого: tasking_ux_start → довести сценарий до finished → tasking_ux_save_baseline → коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
