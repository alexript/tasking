---
schema: 1
id: TSK-01MA4Q6WV05J5FVJ9JTNFKV5YC
kind: task
title: Сценарий завершения и повторного открытия
priority: 610
parent: STO-01MA4Q5MDWXC8THM1SES1WCCV4
created_at: 2026-12-18T13:59:34.496744359Z
updated_at: 2026-12-24T19:27:01.3211804Z
completed_at: 2026-12-24T19:27:01.3211804Z
reopened_at: null
deleted_at: null
---

Добавить `complete-reopen-hierarchy`: проверить `x` для task/subtask/bug, автоматическое завершение предков после активных детей и reopen с восстановлением предков. Для subtask/bug без result проверить видимую ошибку и неизменное состояние, затем успешное завершение после задания результата доступным UI-путём.
