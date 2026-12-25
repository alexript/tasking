---
schema: 1
id: SUB-01MAP4T90CHQ9JNAJWDRAZDEBD
kind: subtask
title: Перевести FixtureForm на resourceFormBase
priority: 30
parent: TSK-01MAP1PZSKWET1CXT1282XTGNW
depends_on:
    - SUB-01MAP4T8ANKA8KW4C0EZNX0MWN
created_at: 2026-12-25T08:24:26.380691556Z
updated_at: 2026-12-25T08:24:46.194595215Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Перевести internal/tui/fixture_form.go (589 строк) на resourceFormBase: сборка формы, save/cancel, заголовок, Esc. Специфичное оставить: список сущностей фикстуры, per-entity формы, live-валидация и version-bump подтверждение.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; SimulationScreen-тесты fixture form проходят.
