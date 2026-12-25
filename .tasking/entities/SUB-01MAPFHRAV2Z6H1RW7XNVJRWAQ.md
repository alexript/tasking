---
schema: 1
id: SUB-01MAPFHRAV2Z6H1RW7XNVJRWAQ
kind: subtask
title: 'Baselines навигации и поиска: tree + search (5 сценариев)'
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T11:32:01.499939409Z
updated_at: 2026-12-25T11:32:01.499939409Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Прогнать и сохранить baselines (persona newcomer, 120x40) для навигации и поиска:

- tree-navigation
- tree-layout-scrolling
- search-fuzzy-unicode
- search-entity-filters
- search-group-sort

Для каждого: tasking_ux_start → довести сценарий до finished → tasking_ux_save_baseline → коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
