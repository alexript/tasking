---
schema: 1
id: SUB-01MAP4T9FSH0Y49TW2T1PRNNY0
kind: subtask
title: Перевести RegressionPlanForm на resourceFormBase
priority: 40
parent: TSK-01MAP1PZSKWET1CXT1282XTGNW
depends_on:
    - SUB-01MAP4T8ANKA8KW4C0EZNX0MWN
created_at: 2026-12-25T08:24:26.873792362Z
updated_at: 2026-12-25T08:24:46.77266209Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Перевести internal/tui/regression_plan_form.go (480 строк) на resourceFormBase: сборка формы, save/cancel, заголовок, Esc. Специфичное оставить: редактор ordered case list (n, Ctrl+D, Delete, Ctrl+Up/Down), preview Markdown (Ctrl+P), сохранение плана с сохранением case IDs.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; SimulationScreen-тесты regression plan form проходят.
