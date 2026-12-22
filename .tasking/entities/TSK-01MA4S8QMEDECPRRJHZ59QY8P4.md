---
schema: 1
id: TSK-01MA4S8QMEDECPRRJHZ59QY8P4
kind: task
title: План изменений PriorityChangePlan
priority: 200
parent: STO-01MA4S6K9AXRB8D1BVTDZP1EWK
result: 'Добавлены service.PlanPriorityChanges и PriorityChangePlan: взаимоисключающие explicit changes/recommendation IDs, обязательный int64 nonnegative priority, duplicate/unknown/deleted checks, expected_version и current_priority recommendation validation, фактические версии для apply, детерминированная сортировка и отдельные no_ops. Любая ошибка отклоняет batch; dry-run не меняет сущности или Markdown. Обновлён PLAN, добавлены тесты. Коммит: d8a9a17. go test ./..., go vet ./..., go build . и coverage 83.0% проходят; race недоступен на windows/arm64.'
created_at: 2026-12-18T14:35:31.854078572Z
updated_at: 2026-12-22T01:15:34.7447614Z
completed_at: 2026-12-22T01:15:34.7447614Z
reopened_at: null
deleted_at: null
---

Реализовать нормализацию batch: явные `{id, priority, expected_version}` или выбранные recommendation IDs, проверку целых значений, duplicate/unknown/deleted ID и соответствия current priority рекомендации. Dry run валидирует весь список без записи; no-op изменения помечаются отдельно, а не вызывают обновление updated_at или файла.
