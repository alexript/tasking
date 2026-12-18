---
schema: 1
id: TSK-01MA4SPYV3VCPXY15W4EW2XX4N
kind: task
title: Query поиска трудоёмких задач
priority: 300
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
created_at: 2026-12-18T14:43:17.987603692Z
updated_at: 2026-12-18T15:19:09.188089415Z
completed_at: null
deleted_at: null
---

Добавить read-only FindComplexTasks с optional ancestor_id, min_score, limit и include_done=false по умолчанию; deleted всегда исключаются из рекомендаций декомпозиции. Учитывать существующих subtask/bug, readiness и блокировки, сортировать по score/priority/created_at/ID с детерминированными tie-breakers. Индекс обновляется после локальных и внешних изменений, повторный запрос воспроизводит результат без записи.
