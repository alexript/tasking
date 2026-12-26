---
schema: 1
id: SUB-01MAT2WMK70J54D9ZG49BTTM9Q
kind: subtask
title: Хелпер hit-testing control по координатам в internal/ux
priority: 10
parent: TSK-01MAT2VPJ8SN8QMDW0S49K39GM
created_at: 2026-12-26T21:07:44.359164508Z
updated_at: 2026-12-26T21:07:44.359164508Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Добавить в internal/ux чистую функцию хит-теста: по UXSnapshot и координатам (x, y) вернуть control_id видимого enabled-контрола, чьи Bounds содержат точку. При перекрытии контролов выбирать наиболее специфичный (меньшая площадь Bounds). Точка вне всех контролов → пустой результат, без ошибки.

## Проверки

Юнит-тесты internal/ux: точка внутри одного контрола; выбор вложенного контрола при перекрытии; невидимые/disabled не выбираются; точка вне контролов. go test ./internal/ux/..., go vet ./...
