---
schema: 1
id: TSK-01MA4S7VKV0TYZKJ9X4Y4ZXKJX
kind: task
title: Query AnalyzePriorities
priority: 300
parent: STO-01MA4S6K6EAHJYVR0XZ5DDRXGT
created_at: 2026-12-18T14:35:03.163053448Z
updated_at: 2026-12-18T15:20:00.651949164Z
completed_at: null
deleted_at: null
---

Добавить read-only анализ по optional ID/ancestor_id или всему проекту с kinds, include_done/deleted, min_score и limit. Результаты сортируются по severity/score, priority и ID с детерминированными tie-breakers; derived indexes обновляются после локальных и внешних изменений, candidate scan ограничен и предсказуем на больших fixtures.
