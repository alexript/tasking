---
schema: 1
id: BUG-01MAMT0DHQMNH7ACCGGWK5YKGW
kind: bug
title: UX fixtures cannot set entity timestamps
priority: 20
parent: TSK-01MA4Q88QF958VG54G3ABK2EPQ
result: '`FixtureEntity` получил опциональные `created_at`, `updated_at`, `completed_at` типа *time.Time с omitempty. UX YAML validator поддерживает pointer-поля и проверяет timestamp как RFC3339 с точным field path. После создания, удаления, завершения и установки зависимостей materializeUXFixture применяет заданные UTC timestamps через атомарную запись и перезагружает isolated service. Тесты подтверждают created/updated с часовым поясом, точный completed_at и nil completed_at у активной сущности; LoadDefinitions проверяет чтение RFC3339, LoadScenarioErrors отклоняет `yesterday`. Пройдены gofmt, go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit c68643f Support timestamps in UX fixtures.'
created_at: 2026-12-24T19:56:18.8717293Z
updated_at: 2026-12-24T20:07:08.3047072Z
completed_at: 2026-12-24T20:07:08.3047072Z
reopened_at: null
deleted_at: null
---

## User scenario

search-date-filters

## Steps to reproduce

Define a UX fixture that needs deterministic created_at, updated_at, and completed_at values for inclusive date-range searches.

## Expected

Fixture entities accept optional RFC3339 timestamps, preserve them in the isolated project, and allow a mix of completed and never-completed entities.

## Actual

`FixtureEntity` exposes only ID, kind, title, description, parent, priority, state, and dependencies. `materializeUXFixture` assigns the current time during creation and completion. There is no schema path for deterministic timestamps.

## Impact

The ready `search-date-filters` task cannot express created/updated/completed from/to boundary cases or verify behavior for entities without completed_at.

## Suggested fix

Add optional timestamp fields with RFC3339 validation, apply them after fixture lifecycle materialization, reload the isolated service, and cover deterministic values and timestamp-free entities with tests.
