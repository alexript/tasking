---
schema: 1
id: TSK-01MA4RMWCWXM64R4GK76ZYC5V0
kind: task
title: Фильтры и ранжирование похожих кандидатов
priority: 200
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
created_at: 2026-12-18T14:24:41.37273932Z
updated_at: 2026-12-18T15:19:08.726648422Z
completed_at: null
deleted_at: null
---

Добавить `limit`, `min_score`, `kinds`, `ancestor_id`, `include_done`, `include_deleted` с безопасными defaults. Исключить исходный ID и unsupported kinds, помечать уже связанные кандидаты; сортировать по убыванию score, затем priority/created_at/ID по зафиксированным правилам. Повторный запрос при неизменных данных даёт тот же список и reasons.
