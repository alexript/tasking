---
schema: 1
id: TSK-01MA4VABQZADVHDHSJVP21PVMC
kind: task
title: Доменная модель планов и cases
priority: 100
parent: STO-01MA4V96ZNABX9YFH0SMV2EN3K
result: 'Введена доменная модель регрессионных планов (коммит 02a1ef3). internal/domain/regression.go: RegressionPlan (стабильный RPL-<ULID>, entity_id, title, Markdown description, упорядоченные cases, created/updated/deleted) и RegressionCase (стабильный RLC-<ULID>, title, preconditions, упорядоченные steps, expected, priority, enabled; position определяется порядком в списке). Валидация: цель плана только task/subtask/bug (по префиксу ID), обязательный title плана; enabled-кейсы требуют title/expected/минимум один непустой step, disabled-кейсы могут быть черновиками; negative priority и duplicate/unknown case IDs отклоняются. SetCases заменяет список с сохранением ID, ReorderCases переупорядочивает по ID (отклоняет несовпадение длины, unknown, дубликаты), Case(id) для поиска, Clone делает глубокие копии. ValidateRegressionPlanTarget: несуществующая цель → ErrEntityNotFound, epic/story → ErrInvalidRegressionTarget, deleted parent → read-only ошибка, done не запрещает. SoftDelete/Restore/Touch по образцу Entity. Добавлено 13 l10n-ключей в 9 локалях. Тесты regression_test.go (7 сценариев). gofmt, go test ./..., vet, build, coverage 83.5% — проходят.'
created_at: 2026-12-18T15:11:22.367615155Z
updated_at: 2026-12-21T10:26:12.325448134Z
completed_at: 2026-12-21T10:26:12.325448134Z
reopened_at: null
deleted_at: null
---

Ввести RegressionPlan и RegressionCase со стабильными RPL/case IDs, связью только с task/subtask/bug и правилами обязательных title/expected/steps, priority и enabled/position. Разрешить несколько планов на сущность, сохранять IDs при редактировании/reorder, отклонять duplicate IDs и пустые enabled cases; deleted parent read-only, done не запрещает работу с планами.
