---
schema: 1
id: BUG-01MAQMHPH239WSV029ASARKE6P
kind: bug
title: 'UX search: одиночный клик по строке результата сразу открывает сущность вместо выбора для Preview'
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Исправлено коммитом 4ec8b5b.

    ## Причина

    MouseTable.MouseHandler (internal/tui/mouse.go) вызывал activate-колбэк на одиночный MouseLeftClick. В поиске и ready-work activate = OpenRow, поэтому одиночный клик по строке результата сразу покидал страницу поиска и открывал сущность, хотя футер обещает открытие только по Enter; Preview кликнутой строки пользователь не видел, а контекст фильтров терялся.

    ## Исправление

    - MouseTable: одиночный клик → только выбор строки (Select, selection-changed обновляет Preview); activate (открытие) — по двойному клику или Enter (SelectedFunc, как и раньше).
    - Убраны redundant-хуки: regression plans и run case list уже обновляли preview через SetSelectionChangedFunc, их activate-дубли удалены; run history открывает детали прогона по двойному клику и Enter.
    - Тесты: TestMouseSearchResultsActivateAndWheel переписан под новую семантику (клик выбирает и обновляет Preview, не покидая поиск; double-click открывает); TestRegressionRunReloadMatchesMCPAndHistory кликает double-click — старое поведение сознательно изменено.

    ## Проверки

    - go test ./... (включая -race прогоны tui ранее в сессии), go vet ./... — зелёно.
    - Аудит всех 14 UX baselines детерминированными реплеями на новом коде: все compare-clean — ни один записанный action-лог не зависел от open-по-одиночному-клику, обновление baselines не потребовалось.
created_at: 2026-12-25T22:18:36.962515753Z
updated_at: 2026-12-26T12:16:04.629224433Z
completed_at: 2026-12-26T12:16:04.629224433Z
reopened_at: null
deleted_at: null
---

## User scenario

search-entity-filters (persona newcomer, 120x40, session UXS-01MAQKKDBHRPKMRGG5RQ1B9N6G)

## Steps to reproduce

1. Open search (/) so the results table and Preview are visible.
2. Left-click once on any result row (e.g. 'Child subtask').

## Expected

A single click selects the row and updates the Preview; the entity opens only on Enter (per the 'Enter open' footer hint) or on double click.

## Actual

The single click immediately left the search page and opened the entity on the main page (page changed search → main, selected_entity_id updated). The Preview never showed the clicked row, and the footer gives no hint that a mouse click opens. Report: RPT-01MAQKKDBHRPKMRGG5RQ1B9N6G, finding FND-000001 (step 31).

## Impact

Mouse users cannot inspect a result in the Preview without leaving the search page; an accidental click discards the current filter context (filters reset when search is reopened), forcing them to re-enter all filter values.

## Suggestion

Make a single click only move the selection (update Preview) and open the entity on Enter/double click, or document click-to-open in the footer.
