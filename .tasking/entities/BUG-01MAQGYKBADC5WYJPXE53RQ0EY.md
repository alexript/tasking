---
schema: 1
id: BUG-01MAQGYKBADC5WYJPXE53RQ0EY
kind: bug
title: 'UX dependencies-validation: The remove shortcut acts on the row the user is looking at, or is disabled when the Candidates panel is focused'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Исправлено в коммите 1b2808f (internal/tui/dependencies.go).

    Поведение: `a` теперь срабатывает только при фокусе панели Candidates (раньше добавлял невидимый выделенный кандидат при фокусе Current). `r` при фокусе Candidates удаляет выделенного кандидата, только если он является текущей зависимостью (иначе no-op); при фокусе Current работает как раньше — удаляет выбранную строку. Общая логика удаления выделена в removeDependency; добавлен метод RemoveHighlightedCandidate. Подсказка в футере («Enter/↓/a add · r remove · Esc close») остаётся корректной.

    Проверки: новые тесты TestDependencyEditorRWithCandidatesFocusRemovesHighlightedDependency (r на не-зависимости — no-op; на зависимости — удаление) и TestDependencyEditorAWithCurrentFocusDoesNotAddInvisibleCandidate. Все 8 тестов DependencyEditor зелёные, go test ./... зелёный, -race по tui (DependencyEditor)/domain/service/mcpserver зелёный. Единственный -race провал ./internal/tui — пресуществующая гонка TestConfirmDeleteButtonsAreSeparatedAndSafeToClick по BUG-01MAQ7F97ESREEPTJA8EWE0CN1, не связана с изменением.

    Ограничение верификации: сессионный MCP-сервер собран до коммита; UX-уровень проверен тестами SimulationScreen. После перезапуска сервера хостом затронутый baseline dependencies-validation стоит перезаписать (его шаг-снапшоты фиксируют старое поведение r); критерии сценария на это не завязаны.
created_at: 2026-12-25T21:15:45.386888615Z
updated_at: 2026-12-25T21:43:08.355384777Z
completed_at: 2026-12-25T21:43:08.355384777Z
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-validation

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

The remove shortcut acts on the row the user is looking at, or is disabled when the Candidates panel is focused

## Actual

With the Candidates panel focused and Work task highlighted as a candidate, pressing r removed Existing dependency from Current dependencies instead of acting on the visible candidate selection

## Impact

A relation the user is not looking at is silently removed; the visible candidate selection misleads about what r will do

## Suggestion

Scope r to the focused panel, or remove the currently highlighted candidate when the Candidates panel is focused

## Evidence

- Report: `RPT-01MAQGAVR9K9H0827J7RMQ8JTY`
- `action-log`: `steps.jsonl`
- `screen-step-000059-after`: `screens/step-000059-after.json`

<!-- tasking-ux:fingerprint=45234a9c2e15ef67101a4d9c471c792b9f311313c76315df4483952a88a1f842 -->
