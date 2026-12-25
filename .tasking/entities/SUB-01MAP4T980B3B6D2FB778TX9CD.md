---
schema: 1
id: SUB-01MAP4T980B3B6D2FB778TX9CD
kind: subtask
title: Перевести CriteriaForm на resourceFormBase
priority: 30
parent: TSK-01MAP1PZSKWET1CXT1282XTGNW
depends_on:
    - SUB-01MAP4T8ANKA8KW4C0EZNX0MWN
created_at: 2026-12-25T08:24:26.624782167Z
updated_at: 2026-12-25T08:24:46.479274527Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Перевести internal/tui/criteria_form.go (543 строки) на resourceFormBase: сборка формы, save/cancel, заголовок, Esc. Специфичное оставить: список критериев, per-criterion формы с expectation-редакторами, live-валидация и version-bump подтверждение.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; SimulationScreen-тесты criteria form проходят.
