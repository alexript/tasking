---
schema: 1
id: SUB-01MAPKY7WNA2BDGNFEYHTHQ6JA
kind: subtask
title: 'Baselines: complete-reopen-hierarchy, delete-confirm-cancel'
priority: 20
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T12:48:44.949704724Z
updated_at: 2026-12-25T12:48:44.949704724Z
completed_at: null
reopened_at: null
deleted_at: null
---

Прогнать и сохранить baselines (persona newcomer, 120x40) для сценариев:

- complete-reopen-hierarchy (max 120 шагов: x с проверкой required-result ошибок, edit form с Result, каскадное завершение/восстановление иерархии)
- delete-confirm-cancel (max 90 шагов: модаль подтверждения, Cancel/Esc, soft delete, trash, restore со стабильным ID)

Для каждого: tasking_ux_start → довести до finished → tasking_ux_save_baseline (copy_snapshots) → авто-коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
