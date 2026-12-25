---
schema: 1
id: SUB-01MAPKYNDVE5KA4C0Q638WPGHX
kind: subtask
title: 'Baselines: move-entity, dependencies-edit'
priority: 21
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T12:48:58.811847988Z
updated_at: 2026-12-25T12:48:58.811847988Z
completed_at: null
reopened_at: null
deleted_at: null
---

Прогнать и сохранить baselines (persona newcomer, 120x40) для сценариев:

- move-entity (max 100 шагов: m между валидными родителями, Esc-отмена, недоступность invalid/done/deleted родителей, стабильность ID)
- dependencies-edit (max 90 шагов: редактор D, fuzzy-фильтр кандидатов, Enter/a добавление, r удаление, d/b навигация)

Для каждого: tasking_ux_start → довести до finished → tasking_ux_save_baseline (copy_snapshots) → авто-коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
