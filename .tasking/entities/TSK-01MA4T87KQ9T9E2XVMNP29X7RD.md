---
schema: 1
id: TSK-01MA4T87KQ9T9E2XVMNP29X7RD
kind: task
title: Встроенные шаблоны сообщений
priority: 0
parent: STO-01MA4T5D7H8GXQX7X1J42B6XYP
created_at: 2026-12-18T14:52:44.023099678Z
updated_at: 2026-12-18T15:18:28.342894053Z
completed_at: null
deleted_at: null
---

Добавить читаемые defaults по операциям: `tasking: create task <ID> <title>`, update/move/complete/reopen/delete/restore, dependencies, document CRUD, config и UX resources; batch использует `tasking: <operation> <count> resources` со списком ID в теле. Сообщение содержит краткий subject и структурированное body с operation, IDs и paths, без timestamps в самом шаблоне и без секретов.
