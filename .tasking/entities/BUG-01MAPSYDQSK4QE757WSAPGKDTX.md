---
schema: 1
id: BUG-01MAPSYDQSK4QE757WSAPGKDTX
kind: bug
title: 'UX dependencies-edit: d jumps to the dependency that blocks the selected entity (Existing dependency, the open one) or cycles through dependencies on repeated presses'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в internal/tui/navigation.go: d выбирает первую незавершённую (блокирующую) зависимость через domain.BlockedDependencies; пока выделение находится на зависимости прежней базы, повторные нажатия d циклируют по всем DependsOn базы (состояние прыжка хранится в dependencyJumpState). docs/keyboard-controls.md обновлён. Тест TestDependencyJumpPrefersBlockingDependencyAndCycles: прыжок к открытой зависимости при завершённой первой, цикл по обеим. Проверки: целевые тесты и полный пакет internal/tui зелёные; go vet и go build . ок. Baseline dependencies-edit обновить отдельно — заблокировано локалью MCP-сервера (BUG-01MAQ7X3BYNF1BG6XM62GHVXFD).'
created_at: 2026-12-25T14:33:42.393754358Z
updated_at: 2026-12-25T18:42:08.008616336Z
completed_at: 2026-12-25T18:42:08.008616336Z
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-edit

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

d jumps to the dependency that blocks the selected entity (Existing dependency, the open one) or cycles through dependencies on repeated presses

## Actual

From Work task (blocked, Depends on: Shortcut candidate [ready], Existing dependency [open], Enter candidate [ready]) d jumped to Shortcut candidate — the first list entry, a non-blocking ready bug; two further d presses produced no state change (no cycling). The open dependency that keeps Work task blocked (Existing dependency) was not reachable via d

## Impact

Users cannot reach the actually-blocking dependency with the advertised key; inspection of why an entity is blocked requires manual tree navigation

## Suggestion

Prefer open/active dependencies for the d jump or cycle through all dependencies on repeated presses

## Evidence

- Report: `RPT-01MAPR52Y522BYC026VVDT25D2`
- `action-log`: `steps.jsonl`
- `screen-step-000062-after`: `screens/step-000062-after.json`

<!-- tasking-ux:fingerprint=fc5492d3cacb64d98b5916a2cabadad03f519bb8823bfac3620d593f3cac2212 -->
