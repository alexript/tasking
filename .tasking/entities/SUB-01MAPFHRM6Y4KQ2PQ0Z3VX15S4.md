---
schema: 1
id: SUB-01MAPFHRM6Y4KQ2PQ0Z3VX15S4
kind: subtask
title: 'Baselines новых функций: grouping/regression/settings/documents/trash/ready-work (6 сценариев)'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: Decomposed
created_at: 2026-12-25T11:32:01.798481873Z
updated_at: 2026-12-26T12:38:42.318183659Z
completed_at: 2026-12-26T12:38:42.318183659Z
reopened_at: null
deleted_at: null
---

## Что сделать

Прогнать и сохранить baselines (persona newcomer, 120x40) для новых функций:

- grouping-newcomer
- regression-plan-newcomer
- settings-display
- documents-markdown-view
- trash-restore
- ready-work-ranking

Для каждого: tasking_ux_start → довести сценарий до finished → tasking_ux_save_baseline → коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
