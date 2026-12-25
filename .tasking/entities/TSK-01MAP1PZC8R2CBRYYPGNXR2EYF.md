---
schema: 1
id: TSK-01MAP1PZC8R2CBRYYPGNXR2EYF
kind: task
title: Вынести общие хелперы валидации UX-моделей из types.go
priority: 30
parent: STO-01MAP1NXQ3YVSV1KVXAYP9CGHN
created_at: 2026-12-25T07:30:12.488809859Z
updated_at: 2026-12-25T07:30:12.488809859Z
completed_at: null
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
