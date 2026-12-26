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
result: 'Миграция на resourceFormBase завершена ранее (SUB-01MAP4T90CHQ9JNAJWDRAZDEBD, SUB-01MAP4T980B3B6D2FB778TX9CD — обе done), но конструкторы остались 80+ строк (newFixtureForm 83, newCriteriaForm 93), остаток декомпозирован по секциям. В resource_form.go введены общие хелперы: buttonSpec + newButtonRow (строка кнопок add/update/duplicate/delete/reorder + возврат кнопок для навигации фокуса) и newListPanel (бордюрная панель списка). newFixtureForm разбит на configureEntityFields/configureEntityForm/configureList/buildButtonRow/assembleLayout; newCriteriaForm — на configureCriterionFields (включая tri-state опции)/configureCriterionForm/configureList/buildButtonRow/assembleLayout. Порядок инициализации и поведение сохранены. Проверки: gofmt, go test ./... (включая SimulationScreen-тесты форм internal/tui), go vet ./..., go build . — все пройдены. Коммит: 3337bb7.'
created_at: 2026-12-25T09:00:51.349345129Z
updated_at: 2026-12-26T22:43:49.03859389Z
completed_at: 2026-12-26T22:43:49.03859389Z
reopened_at: null
deleted_at: null
---

## Что сделать

newCriteriaForm (95 строк) и newFixtureForm (85 строк) — конструкторы форм UX-ресурсов. Они сократятся естественным образом при переводе форм на resourceFormBase (SUB «Перевести FixtureForm/CriteriaForm на resourceFormBase»): вынести общий каркас список+форма+кнопки+hint в базу. Если после миграции конструкторы всё ещё 80+ — декомпозировать остаток по секциям.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; SimulationScreen-тесты форм проходят.
