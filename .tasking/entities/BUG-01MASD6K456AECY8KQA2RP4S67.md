---
schema: 1
id: BUG-01MASD6K456AECY8KQA2RP4S67
kind: bug
title: 'UX settings-display: Each action row in Help shows the assigned key together with the action id and description, e.g. "A agent.open agent for entity"'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в коммите 6d0ecff. Причина: ShowHelp (internal/tui/presentation.go) форматировал строки списка действий как «id + label» и не выводил клавиши ни в одном режиме (не глиф-фолбэк). Добавлен столбец клавиш через keyBindingName (тот же формат, что в status hints): «%-28s %-12s %s», множественные клавиши через «/» (например, navigation.collapse → «-/Ctrl+Left»). Добавлен TestHelpListsKeysForActions (проверяет наличие клавиши в строках settings.open и navigation.collapse). Проверки: go test ./..., go test -race (tui/service/storage), go vet, go build — все зелёные. Следствие: baseline settings-display содержит экран Help и устарел после изменения — требуется перезапись после перезапуска MCP-сервера со свежей сборкой (сервер сейчас stale).'
created_at: 2026-12-26T14:48:41.86138506Z
updated_at: 2026-12-26T14:57:25.236672602Z
completed_at: 2026-12-26T14:57:25.236672602Z
reopened_at: null
deleted_at: null
---

## User scenario

settings-display

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

Each action row in Help shows the assigned key together with the action id and description, e.g. "A agent.open agent for entity"

## Actual

The Actions list renders lines like "agent.open                   agent for entity" and "search.open                  search" — action id and description are visible but the assigned key (A, /, etc.) is not shown anywhere in the list. Only the generic keyboard section (Up/Down, Enter, Esc) shows keys.

## Impact

A user opening Help to learn shortcuts cannot see which key triggers each action; the screen titled "Help and active key bindings" shows bindings without keys, so keyboard discovery fails.

## Suggestion

Include the key column in each Actions row (or verify the key column renders in Nerd Font never/auto mode if it is hidden by a glyph fallback).

## Evidence

- Report: `RPT-01MASCSFFV2EJX9R4Z2BAED1MF`
- Control: `help.open`
- `action-log`: `steps.jsonl`
- `screen-step-000032-after`: `screens/step-000032-after.json`

<!-- tasking-ux:fingerprint=d10d3b2beadc92b848628f689ff1c518c7a5b96d913a29f84a6383e364affc5e -->
