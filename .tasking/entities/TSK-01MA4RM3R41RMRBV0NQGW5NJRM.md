---
schema: 1
id: TSK-01MA4RM3R41RMRBV0NQGW5NJRM
kind: task
title: Доменные правила related_to
priority: 100
parent: STO-01MA4RJTS3MTK7MBNKYRBBKZN6
created_at: 2026-12-18T14:24:16.132244493Z
updated_at: 2026-12-18T15:19:08.36561442Z
completed_at: null
deleted_at: null
---

Добавить симметричную many-to-many связь для task/subtask/bug с запретом self-link, unsupported kind и неизвестных ID. Повторный Link идемпотентен, направление вызова не меняет результат; удалённые сущности не связываются до restore, done допускаются для аналитических ссылок. Связь не влияет на dependencies/readiness/completion/PickWork.
