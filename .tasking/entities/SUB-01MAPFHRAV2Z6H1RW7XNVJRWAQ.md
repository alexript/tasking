---
schema: 1
id: SUB-01MAPFHRAV2Z6H1RW7XNVJRWAQ
kind: subtask
title: 'Baselines навигации и поиска: tree + search (5 сценариев)'
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Все 5 UX-baseline сценариев навигации и поиска записаны в en-US (120x40, persona newcomer) и проверены replay-совместимостью:
    1. tree-navigation — baseline, replay 12/12 OK. Баг BUG-01MAQK58M4DAZ5FCW2WFPCHT4R (Up на первой строке переключает Details на группу).
    2. tree-layout-scrolling — baseline, replay 11/11 OK.
    3. search-fuzzy-unicode — baseline, replay 9/9 OK.
    4. search-entity-filters — baseline, replay 16/16 OK. Баг BUG-01MAQMHPH239WSV029ASARKE6P (одиночный клик по результату сразу открывает сущность).
    5. search-group-sort — baseline (report RPT-01MAQMK39C0K25R1R137WNSX9P), replay 15/15 критериев OK, 72 шага. Все 7 режимов сортировки и детерминированность tie подтверждены; группировка parent/kind/state/priority работает. Найдены дефекты: BUG-01MAQP3A02WW0FT7GY711ME3MM (grouped-вид: пустые заголовки групп, пустой Preview на строке заголовка, обрезка названий при Group=parent), BUG-01MAQP3ACQ4Q6FVFEBRG89HEP9 (в форме фильтров нет контрола лимита результатов — критерий limited_preview невыполним).
created_at: 2026-12-25T11:32:01.499939409Z
updated_at: 2026-12-25T22:46:22.489467327Z
completed_at: 2026-12-25T22:46:22.489467327Z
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
