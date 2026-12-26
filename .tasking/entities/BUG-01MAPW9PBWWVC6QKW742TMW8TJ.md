---
schema: 1
id: BUG-01MAPW9PBWWVC6QKW742TMW8TJ
kind: bug
title: 'Race: TestConfirmDeleteButtonsAreSeparatedAndSafeToClick — конкурентный доступ к tview.Pages (RemovePage vs GetFrontPage)'
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Дубликат BUG-01MAQ7F97ESREEPTJA8EWE0CN1 — та же гонка (RemovePage/HasFocus Pages против опроса GetFrontPage из тест-горутины в TestConfirmDeleteButtonsAreSeparatedAndSafeToClick). Исправлено коммитом 4b4e9c9: within() выполняет проверки в UI-горутине через QueueUpdateDraw; полный `go test -race ./...` зелёный end-to-end. Отдельных действий не требуется.'
created_at: 2026-12-25T15:14:48.828948766Z
updated_at: 2026-12-26T12:31:40.849092586Z
completed_at: 2026-12-26T12:31:40.849092586Z
reopened_at: null
deleted_at: null
---

## Проблема

`go test -race ./...` падает в `TestConfirmDeleteButtonsAreSeparatedAndSafeToClick` (internal/tui/navigation_test.go) с data race: конкурентный доступ к `tview.Pages` между `App.finishDelete` → `Pages.RemovePage` (горутина 200, вызов `Pages.HasFocus` внутри RemovePage) и тестовой горутиной 199 (`Pages.GetFrontPage` из func8/func3 теста). Race воспроизводится на чистом дереве без незавершённых изменений (проверено через git stash, -count=3).

## Влияние

Стандартная проверка AGENTS.md `go test -race ./...` не проходит; блокирует валидацию любых изменений в internal/tui (встречено при работе над BUG-01MAPQ6RDYND3VPYHWD8RFJXSZ 2026-12-25).

## Зацепки

- Стек: tview pages.go RemovePage → HasFocus (без общей блокировки на чтение/запись pages) против GetFrontPage.
- Тест запускает реальный event loop на SimulationScreen (см. result BUG-01MAPMJ7MMK0GBX9CA9DMZDWEZ) и опрашивает Pages из отдельной горутины.

## Направление исправления

Синхронизировать доступ к Pages в тесте (опрос через app.queueUpdate/uiValue) либо в finishDelete выполнять RemovePage через QueueUpdateDraw. После исправления -race должен проходить стабильно (-count≥3).
