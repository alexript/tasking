---
schema: 1
id: SUB-01MAP6WYRNJTJHF4DJSCGZADN7
kind: subtask
title: Сократить newCriteriaForm и newFixtureForm через resourceFormBase
priority: 190
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
depends_on:
    - SUB-01MAP4T90CHQ9JNAJWDRAZDEBD
    - SUB-01MAP4T980B3B6D2FB778TX9CD
created_at: 2026-12-25T09:00:51.349345129Z
updated_at: 2026-12-25T09:01:01.301851922Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

newCriteriaForm (95 строк) и newFixtureForm (85 строк) — конструкторы форм UX-ресурсов. Они сократятся естественным образом при переводе форм на resourceFormBase (SUB «Перевести FixtureForm/CriteriaForm на resourceFormBase»): вынести общий каркас список+форма+кнопки+hint в базу. Если после миграции конструкторы всё ещё 80+ — декомпозировать остаток по секциям.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; SimulationScreen-тесты форм проходят.
