---
schema: 1
id: BUG-01MAQCWKR01HXF0JWDYB10ZFFV
kind: bug
title: 'UX dependencies-validation: Typing the letter r into the fuzzy search input enters "r" into the query text and does not modify dependencies'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено коммитом fe69bd0. Причина: input capture редактора зависимостей (internal/tui/dependencies.go) вызывал AddSelected/RemoveSelected по рунам a/r всякий раз, когда фокус не принадлежал спискам редактора, — в том числе когда фокус был на текстовом контроле. Воспроизведение через реальный UX-драйвер (точная последовательность из отчёта RPT-01MAQCHTM534XM3E0WJYC7QN34): клик по полю нечёткого поиска оставляет фокус на текстовом контроле, и набор «direct» приводил к «diect» + удалению выбранной зависимости. Лечение: шорткаты a/r закрыты guard-ом acceptsRuneInput (тот же идиом, что в глобальном handleKey) — при фокусе на любом текстовом контроле руны уходят ввода, а не шорткатам. Регрессионный тест TestDependencyEditorTypingViaDriverNeverTriggersShortcuts (сквозной, UXDriver: клики + набор текста + снапшот). Проверки: gofmt, go vet, go build, go test ./internal/tui — зелёные; go test ./internal/ux ./internal/mcpserver — зелёные (в полном go test ./... отмечены транзиентные флаки mcpserver при параллельных прогонах в общем чекауте, изолированно не воспроизводятся). Остаточное наблюдение для будущих расследований: после клика по полю поиска Application.GetFocus() возвращает *tview.TextArea с тем же прямоугником, что и InputField, — пользовательски наблюдаемых дефектов после фикса нет, но механизм фокуса при клике заслуживает отдельной проверки при следующих работах с мышиным вводом. Важно: исправление в исходниках; работающий процесс MCP-сервера использует старый бинарь.'
created_at: 2026-12-25T20:04:45.952894226Z
updated_at: 2026-12-25T20:46:13.910904147Z
completed_at: 2026-12-25T20:46:13.910904147Z
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-validation

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

Typing the letter r into the fuzzy search input enters "r" into the query text and does not modify dependencies

## Actual

The typed query appears as "diect" (the letter r is missing from the input) and simultaneously the Existing dependency was removed from Work task: Current dependencies became empty, Relations panel shows "Зависит от: 0", and Work task state changed from blocked to ready. The r keypress was handled by the remove-binding while the fuzzy search input had focus.

## Impact

Users cannot search candidates containing r; typing silently deletes the selected existing dependency, losing relations and flipping the entity from blocked to ready without any confirmation

## Suggestion

Route key events to the focused input first and suppress editor-level remove/add bindings while the search field has focus, or use modifiers for remove

## Evidence

- Report: `RPT-01MAQCHTM534XM3E0WJYC7QN34`
- Control: `dependencies.search`
- `action-log`: `steps.jsonl`
- `screen-step-000009-after`: `screens/step-000009-after.json`

<!-- tasking-ux:fingerprint=df0adbc1523334d0ff250941a49fa075e35618f69bc8c30c697a6ea6001d1f10 -->
