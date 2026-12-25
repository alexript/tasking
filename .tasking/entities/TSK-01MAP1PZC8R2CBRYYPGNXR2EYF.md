---
schema: 1
id: TSK-01MAP1PZC8R2CBRYYPGNXR2EYF
kind: task
title: Вынести общие хелперы валидации UX-моделей из types.go
priority: 30
parent: STO-01MAP1NXQ3YVSV1KVXAYP9CGHN
result: 'Создан internal/ux/validation.go с неэкспортируемыми хелперами: requiredString, requiredError ("<name> is required"), positiveError ("<name> must be positive"), exactVersionError, minimumVersionError, supportedFieldVersionError ("unsupported <name> <value>"), blankMatcherError ("<name> cannot be blank"), remember (дедупликация ID в map). Все 14 методов Validate в internal/ux/types.go переписаны через хелперы с сохранением точных текстов ошибок и порядка проверок (на текстах опираются тесты и UX-сценарии). Публичные сигнатуры не изменены. types.go: 1189 → 1175 строк. Проверки: gofmt, go vet, go build, go test ./internal/... — зелёные. Коммит: 93a3978 refactor(ux): extract shared validation helpers for model Validate methods'
created_at: 2026-12-25T07:30:12.488809859Z
updated_at: 2026-12-25T08:41:48.629249049Z
completed_at: 2026-12-25T08:41:48.629249049Z
reopened_at: null
deleted_at: null
---

## Проблема

internal/ux/types.go (1189 строк) содержит 14 методов `Validate()` для UX-моделей (Persona, Scenario, SuccessCriteria, Fixture, FixtureEntity, ControlSnapshot, UXSnapshot, Action, Evidence, Step, Finding, CriterionResult, Report). Каждый повторяет один и тот же боилерплейт: проверки `strings.TrimSpace(x) == ""` с "%s is required", positive-чеки версий, одинаковые map'ы дедупликации ID с "duplicate id %q", проверки ссылок на evidence.

## Что сделать

- Ввести неэкспортируемые хелперы валидации в internal/ux (requiredField, requiredPositive, uniqueIDs и т.п.).
- Переписать Validate через хелперы, сохранив точные тексты ошибок — на них опираются тесты и UX-сценарии.
- Не менять публичные сигнатуры и поведение.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .
