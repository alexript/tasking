---
schema: 1
id: SUB-01MAP4T980B3B6D2FB778TX9CD
kind: subtask
title: Перевести CriteriaForm на resourceFormBase
priority: 30
parent: TSK-01MAP1PZSKWET1CXT1282XTGNW
depends_on:
    - SUB-01MAP4T8ANKA8KW4C0EZNX0MWN
result: 'CriteriaForm переведён на resourceFormBase по тому же паттерну, что FixtureForm: встроен resourceFormBase (собственные app/Form/Layout удалены), newResourceFormBase заменяет ручную сборку и дублирующий border/style, заголовок через setTitle, show через resourceFormBase.show (фокус Form для пустого списка критериев, иначе List), close через closeToMain с возвратом на scenario-form. Специфичное сохранено: список критериев, per-criterion поля с tristate/expectation-редакторами, live-валидация и version-bump подтверждение. Проверки: gofmt, go vet, go build, SimulationScreen-тесты criteria/scenario проходят; полный прогон — в конце пачки. Коммит 1e64b0c.'
created_at: 2026-12-25T08:24:26.624782167Z
updated_at: 2026-12-25T09:46:12.97062321Z
completed_at: 2026-12-25T09:46:12.97062321Z
reopened_at: null
deleted_at: null
---

## Что сделать

Перевести internal/tui/criteria_form.go (543 строки) на resourceFormBase: сборка формы, save/cancel, заголовок, Esc. Специфичное оставить: список критериев, per-criterion формы с expectation-редакторами, live-валидация и version-bump подтверждение.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; SimulationScreen-тесты criteria form проходят.
