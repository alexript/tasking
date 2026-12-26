---
schema: 1
id: SUB-01MAP6WW1SV4PDK7072G1TG79P
kind: subtask
title: Декомпозиция Report.Validate и Fixture.Validate в internal/ux/types.go
priority: 100
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'Fixture.Validate разбит на фазовые методы: validateEntities (индекс + дубликаты), validateHierarchy (родители и depends_on), validateDependencyCycles, validateStates (declared vs derived), validateDocuments, validateThemes + существующий validateFixtureConfiguration. Report.Validate: validateIdentifiers, validateVersions, validateRequiredFields, validateTimestamps, validateEvidence (возвращает ids для ссылок), validateSteps, validateFindings, validateCriteria; события и снапшоты остались в теле Validate. Тексты ошибок и порядок проверок сохранены (проверка parent_id по множеству id эквивалентно переведена на индекс-мапу). Проверки: gofmt, go test ./... (включая тесты текстов ошибок internal/ux), go vet ./..., go build . — все пройдены. Коммит: edc038b.'
created_at: 2026-12-25T09:00:48.569270036Z
updated_at: 2026-12-26T22:09:44.639730717Z
completed_at: 2026-12-26T22:09:44.639730717Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить Report.Validate (113 строк, internal/ux/types.go:937) и Fixture.Validate (104 строки, :227) на осмысленные подфункции (проверки сущностей, документов, тем, состояний) с сохранением точных текстов ошибок и порядка проверок. Хелперы валидации уже введены (validation.go).

## Проверки

gofmt, go test ./..., go vet ./..., go build .; тесты текстов ошибок проходят.
