---
schema: 1
id: TSK-01MA4S8QMEDECPRRJHZ59QY8P4
kind: task
title: План изменений PriorityChangePlan
priority: 200
parent: STO-01MA4S6K9AXRB8D1BVTDZP1EWK
created_at: 2026-12-18T14:35:31.854078572Z
updated_at: 2026-12-18T15:20:00.816477952Z
completed_at: null
deleted_at: null
---

Реализовать нормализацию batch: явные `{id, priority, expected_version}` или выбранные recommendation IDs, проверку целых значений, duplicate/unknown/deleted ID и соответствия current priority рекомендации. Dry run валидирует весь список без записи; no-op изменения помечаются отдельно, а не вызывают обновление updated_at или файла.
