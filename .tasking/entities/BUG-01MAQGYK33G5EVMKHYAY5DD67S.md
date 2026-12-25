---
schema: 1
id: BUG-01MAQGYK33G5EVMKHYAY5DD67S
kind: bug
title: 'UX dependencies-validation: Dependency validation errors name the entities by their titles so the user can understand which relation was rejected'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Исправлено в коммите c5fae7f.

    Изменения:
    1. internal/domain/dependencies.go: сообщения depends_self, dependency_type и adding_cycle теперь получают заголовки сущностей вместо сырых ID. «Error: TSK-...: dependency cycle: TSK-... depends on itself» стало «Work task: dependency cycle: Work task depends on itself»; «adding Direct task -> Work task»; «Validation epic has type epic».
    2. internal/domain/entity.go: EntityError получил опциональный Label — человекочитаемое имя для рендера; WithEntityID сохранён, добавлен WithEntityLabel. Машинный ID остаётся в EntityError.ID.
    3. internal/service/service.go (mutate): обёртка ошибок мутаций использует заголовок сущности (current.Title) как префикс вместо ID.
    4. internal/domain/status.go: ValidateCompletionResult тоже подписывает ошибку заголовком.

    Машинная потребность MCP не пострадала: classifyError по-прежнему извлекает EntityID через errors.As(EntityError) — структурированный код/EntityID/Field не изменились (localization_test зелёный).

    Проверки: новые тесты TestDependencyValidationErrorsNameEntityTitles (domain: сообщения содержат заголовки и не содержат ID) и расширенный TestServiceLifecycle (service: префикс-заголовок + сохранность EntityError.ID). go test ./..., go vet, -race по domain/service — зелёные; полный прогон ./... зелёный.

    Ограничение верификации: сессионный MCP-сервер собран до этого коммита, поэтому UX-уровень проверен через тесты internal/tui (SimulationScreen, новый код) и домен/сервис-тесты, а не через живой прогон сценария. После перезапуска сервера хостом имеет смысл обновить затронутые baselines (dependencies-validation, dependency-readiness): их шаг-снапшоты содержат старые ID-сообщения. Критерии сценариев (status_level/status_contains, page) на текст не завязаны, поэтому регрессионный детектор ложных диффов не даст.
created_at: 2026-12-25T21:15:45.123839415Z
updated_at: 2026-12-25T21:34:19.155176629Z
completed_at: 2026-12-25T21:34:19.155176629Z
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-validation

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

Dependency validation errors name the entities by their titles so the user can understand which relation was rejected

## Actual

The status line shows machine IDs: Error: TSK-01MAQGAVQ7H91EAPH5F8S4M0P3: dependency cycle: TSK-01MAQGAVQ7H91EAPH5F8S4M0P3 depends on itself (and similar ID-only messages for direct/transitive cycle rejections)

## Impact

Users cannot map raw IDs to entity titles shown in the tree; they must guess which relation caused the error

## Suggestion

Render entity titles (with kind) in dependency error messages, e.g. Error: dependency cycle: Work task depends on itself

## Evidence

- Report: `RPT-01MAQGAVR9K9H0827J7RMQ8JTY`
- `action-log`: `steps.jsonl`
- `screen-step-000059-after`: `screens/step-000059-after.json`

<!-- tasking-ux:fingerprint=148c588fd211d50bdf250772e06c6593c74fc88340b086fefcd6742977f19c32 -->
