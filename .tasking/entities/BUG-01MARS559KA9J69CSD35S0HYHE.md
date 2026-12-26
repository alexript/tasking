---
schema: 1
id: BUG-01MARS559KA9J69CSD35S0HYHE
kind: bug
title: Тот же класс дефекта stale currentItem при mouse-клике в других списках (documents, trash, ux-экраны)
priority: 20
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: Decomposed
created_at: 2026-12-26T08:58:23.411447841Z
updated_at: 2026-12-26T09:20:57.495572621Z
completed_at: 2026-12-26T09:20:57.495572621Z
reopened_at: null
deleted_at: null
---

## Контекст

При исправлении BUG-01MAPSYDFCKMW7HBV7NF1D5MSN (dependencies editor: клик удалял не ту строку) выяснилось, что tview.List.MouseHandler вызывает selected-колбэк ДО обновления currentItem, поэтому любой SetSelectedFunc, читающий GetCurrentItem()/GetSelection() вместо переданного индекса, при mouse-клике работает со строкой, выбранной до клика (обычно 0). dependencies.go исправлен (AddCandidateAt/RemoveCurrentAt принимают индекс колбэка).

## Подозреваемые места (аналогичный паттерн)

- internal/tui/documents.go:45 — OpenSelected читает текущий элемент списка документов
- internal/tui/lifecycle.go:136 — trash RestoreSelected
- internal/tui/group_lifecycle.go:68 — RestoreSelected
- internal/tui/ux_relations.go:46, internal/tui/ux_resources.go:56 — OpenSelected
- internal/tui/ux_baseline_save.go:74 — выбор baseline
- internal/tui/persona_form.go:131 — goals list

Также проверить tview.Table (аналогичный порядок в MouseHandler?) для колбэков, читающих GetSelection() вместо переданного row.

## Что сделать

Для каждого экрана: подтвердить mouse-кликом на непервой строке, что срабатывает не тот элемент; исправить передачей индекса из колбэка; добавить SimulationScreen-тест. Если поведение экрана специфицировано иначе (например, клик должен только выбирать, а активация — по Enter), оформить отдельный баг по UX-сценарию.

## Проверки

go test ./..., go test -race ./internal/tui/; новые mouse-тесты падают на коде до исправления.
