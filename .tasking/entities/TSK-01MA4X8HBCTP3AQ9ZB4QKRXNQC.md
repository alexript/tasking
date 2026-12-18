---
schema: 1
id: TSK-01MA4X8HBCTP3AQ9ZB4QKRXNQC
kind: task
title: Многопроектность и синхронизация user state
priority: 700
parent: STO-01MA4X5B63QK4KQBAJE6BA3YE2
created_at: 2026-12-18T15:45:19.724124856Z
updated_at: 2026-12-18T15:45:19.724124856Z
completed_at: null
deleted_at: null
---

Обеспечить независимые memberships одной группы в разных проектах, reload после внешнего изменения XDG state и согласованную сериализацию нескольких TUI-процессов через user lock/expected version. Проверить restart, удалённый project/entity, переименование группы во всех проектах и отсутствие записей в project Git или auto-commit ChangeSet.
