---
schema: 1
id: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
kind: task
title: Записать baselines для базового набора сценариев (ядро MVP и основные операции)
priority: 40
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
created_at: 2026-12-25T07:47:59.657987587Z
updated_at: 2026-12-26T19:59:45.599823636Z
completed_at: 2026-12-26T19:59:45.599823636Z
reopened_at: 2026-12-26T19:03:27.623209659Z
deleted_at: null
---

## Проблема

В `.tasking/ux/scenarios` 41 сценарий, но baseline есть только у create-first-task. Добавленные 24–25 декабря сценарии — grouping (2), regression plans (2), settings (4), documents (2), search (6), dependencies (3), trash, ready work (2), move, complete/reopen, delete-confirm, change-theme, find-and-edit-task, session-restart, responsive-resize, external-update-conflict, diagnostics (2), agent-экраны (7), tree (2) — не имеют опорных отчётов, поэтому tasking_ux_replay и tasking_ux_compare не могут обнаруживать по ним регрессии.

## Что сделать

Определить и записать базовый набор baselines (персона newcomer, 120x40, при значимости — experienced и 80x24):

1. Ядро MVP: find-and-edit-task, change-theme.
2. Основные операции сущностей: complete-reopen-hierarchy, delete-confirm-cancel, move-entity, dependencies-edit, dependencies-validation, dependency-readiness.
3. Навигация и поиск: tree-navigation, tree-layout-scrolling, search-fuzzy-unicode, search-entity-filters, search-group-sort.
4. Новые функции: grouping-newcomer, regression-plan-newcomer, settings-display, documents-markdown-view, trash-restore, ready-work-ranking.

Для каждого: прогнать сценарий на текущем TUI, довести до finished, сохранить baseline через tasking_ux_save_baseline, закоммитить. Находки оформлять багами по иерархии, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; файлы в .tasking/ux/baselines валидны (json + md), git-рабочее дерево чисто после коммитов.
