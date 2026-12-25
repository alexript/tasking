---
schema: 1
id: BUG-01MAPSYCY5GYWVP3HMNMFM4CSQ
kind: bug
title: 'UX dependencies-edit: After filtering the Candidates list, pressing Enter (advertised as ''Enter adds'' in the Candidates header and ''a add'' in the footer) adds the highlighted/first candidate, or Down/Tab moves focus into the list'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в internal/tui/dependencies.go: SetDoneFunc на поле fuzzy-фильтра добавляет верхнего отфильтрованного кандидата по Enter; InputCapture Layout переводит фокус: Down/Tab из фильтра в список кандидатов, Tab/Backtab циклируют фильтр → кандидаты → текущие зависимости; refreshCandidates сбрасывает выделение на первый матч. Footer и docs/keyboard-controls.md дополнены. Тесты: TestDependencyEditorEnterAddsFilteredCandidateAndDownMovesFocus, TestDependencyEditorTabCyclesFocus. Проверки: go test ./... зелёный; go vet и go build . ок. Baseline dependencies-edit НЕ обновлён: replay в текущем окружении идёт в локали ru-RU, а исходный baseline на en-US — записано несовместимость в BUG-01MAQ7X3BYNF1BG6XM62GHVXFD; baseline обновить после её исправления или перезапуска MCP-сервера в en-US.'
created_at: 2026-12-25T14:33:41.573440055Z
updated_at: 2026-12-25T18:37:58.706585215Z
completed_at: 2026-12-25T18:37:58.706585215Z
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-edit

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

After filtering the Candidates list, pressing Enter (advertised as 'Enter adds' in the Candidates header and 'a add' in the footer) adds the highlighted/first candidate, or Down/Tab moves focus into the list

## Actual

After typing a fuzzy filter, Enter on the keyboard produced no state change (step 7), Down produced no change (step 8), Tab produced no change (step 9); only a mouse click on the candidate row added it (step 10)

## Impact

Keyboard-only users cannot add a dependency after filtering; the advertised Enter/a add flow silently does nothing and the user must fall back to the mouse

## Suggestion

Keep keyboard focus functional: Enter adds the top filtered candidate from the fuzzy input, or Down moves selection into the Candidates list

## Evidence

- Report: `RPT-01MAPR52Y522BYC026VVDT25D2`
- Control: `entity-form.parent`
- `action-log`: `steps.jsonl`
- `screen-step-000010-after`: `screens/step-000010-after.json`

<!-- tasking-ux:fingerprint=e2a5946d35b10965ec391a8889ca1a24c59cbb0510192d97d8c821e7383ec263 -->
