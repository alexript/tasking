---
schema: 1
id: SUB-01MAP4T90CHQ9JNAJWDRAZDEBD
kind: subtask
title: Перевести FixtureForm на resourceFormBase
priority: 30
parent: TSK-01MAP1PZSKWET1CXT1282XTGNW
depends_on:
    - SUB-01MAP4T8ANKA8KW4C0EZNX0MWN
result: 'FixtureForm переведён на resourceFormBase: встроен resourceFormBase (собственные app/Form/Layout удалены), newResourceFormBase заменяет ручную сборку формы и дублирующий border/style, заголовок через setTitle, show через resourceFormBase.show (фокус Form для пустой фикстуры, иначе List), close через closeToMain с возвратом на scenario-form. Специфичное сохранено: список сущностей, per-entity поля, live-валидация (refreshHint) и version-bump подтверждение. Проверки: gofmt, go vet ./..., go build ., go test ./... (весь, exit=0), SimulationScreen-тесты fixture form проходят. go test -race ./... не проходит из-за пре-существующей гонки в TestUXAgentFixturePermissionsUseExplicitDecisions (agent.go:410/423), воспроизводится на чистом HEAD, зафиксировано в BUG-01MAP8XE33GWDN7XTTT7EFXVPW. Коммит edc4f08.'
created_at: 2026-12-25T08:24:26.380691556Z
updated_at: 2026-12-25T09:40:11.862124385Z
completed_at: 2026-12-25T09:40:11.862124385Z
reopened_at: null
deleted_at: null
---

## Что сделать

Перевести internal/tui/fixture_form.go (589 строк) на resourceFormBase: сборка формы, save/cancel, заголовок, Esc. Специфичное оставить: список сущностей фикстуры, per-entity формы, live-валидация и version-bump подтверждение.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; SimulationScreen-тесты fixture form проходят.
