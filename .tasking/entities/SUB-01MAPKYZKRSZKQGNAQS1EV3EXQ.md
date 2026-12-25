---
schema: 1
id: SUB-01MAPKYZKRSZKQGNAQS1EV3EXQ
kind: subtask
title: 'Baselines: dependencies-validation, dependency-readiness'
priority: 22
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
depends_on:
    - BUG-01MAQFAX8VVFDTJ78QSBB790RF
created_at: 2026-12-25T12:49:09.24049291Z
updated_at: 2026-12-25T20:47:39.755143818Z
completed_at: null
reopened_at: null
deleted_at: null
---

Прогнать и сохранить baselines (persona newcomer, 120x40) для сценариев:

- dependencies-validation (max 120 шагов: отказ self-dependency, direct/transitive cycle с сохранением связей, ошибки для epic/story, фильтр done/deleted кандидатов)
- dependency-readiness (проверка readiness/blocked состояний через зависимости)

Для каждого: tasking_ux_start → довести до finished → tasking_ux_save_baseline (copy_snapshots) → авто-коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
