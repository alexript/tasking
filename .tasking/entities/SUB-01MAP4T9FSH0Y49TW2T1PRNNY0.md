---
schema: 1
id: SUB-01MAP4T9FSH0Y49TW2T1PRNNY0
kind: subtask
title: Перевести RegressionPlanForm на resourceFormBase
priority: 40
parent: TSK-01MAP1PZSKWET1CXT1282XTGNW
depends_on:
    - SUB-01MAP4T8ANKA8KW4C0EZNX0MWN
result: |-
    Выполнено коммитом 935aa9d.

    ## Что сделано

    RegressionPlanForm переведён на resourceFormBase (встраивание, как в CriteriaForm/FixtureForm/PersonaForm):
    - Конструктор использует newResourceFormBase (focusedForm с бордюром + row-flex Layout) вместо ручной сборки Form/Layout/бордюра.
    - Пара Save/Cancel собирается через addSaveCancelButtons(save, requestClose) — ошибки save по-прежнему уходят в app status.
    - Показ страницы — через base.show/focus, заголовок — через base.setTitle с ActionCreate/ActionEdit по флагу creating.

    Специфика формы сохранена без изменений: редактор ordered case list (n, Ctrl+D, Delete, Ctrl+Up/Down, hint), Markdown-preview (Ctrl+P, рендер по ширине через detailsPanel), модалки несохранённых изменений и version-conflict с reload, сохранение плана с сохранением case IDs, кастомный close с возвратом на fromPage (regressions/regression-plan) и фокусом viewer/Table.

    ## Проверки

    gofmt, go vet ./..., go build ., go test ./... (все пакеты), go test -race ./internal/tui/ — зелёно; SimulationScreen-тесты regression plan form (regression_plan_form_test.go, regressions_test.go, regression_mcp_reload_test.go и др.) проходят. Рефакторинг поведение не менял — baselines и tape/GIF не затронуты по правилам AGENTS.md.
created_at: 2026-12-25T08:24:26.873792362Z
updated_at: 2026-12-26T12:29:09.690218383Z
completed_at: 2026-12-26T12:29:09.690218383Z
reopened_at: null
deleted_at: null
---

## Что сделать

Перевести internal/tui/regression_plan_form.go (480 строк) на resourceFormBase: сборка формы, save/cancel, заголовок, Esc. Специфичное оставить: редактор ordered case list (n, Ctrl+D, Delete, Ctrl+Up/Down), preview Markdown (Ctrl+P), сохранение плана с сохранением case IDs.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; SimulationScreen-тесты regression plan form проходят.
