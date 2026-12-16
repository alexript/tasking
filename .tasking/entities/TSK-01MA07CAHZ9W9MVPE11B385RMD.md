---
schema: 1
id: TSK-01MA07CAHZ9W9MVPE11B385RMD
kind: task
title: Исправить состояние ready для сущностей без зависимостей
priority: 10
parent: STO-01MA076RGA19AQZ0R8HXAZB624
created_at: 2026-12-16T20:05:57.439435073Z
updated_at: 2026-12-16T20:05:57.439435073Z
completed_at: null
deleted_at: null
---

По PLAN.md 2.5 открытая сущность готова, когда все её зависимости завершены; это включает пустой список зависимостей. Сейчас internal/domain/status.go возвращает open при пустом depends_on, хотя Service.Ready и PickWork уже считают такую листовую задачу доступной. В результате tasking_ready и фильтр states=[ready] противоречат друг другу.

Нужно согласовать EntityState, Ready, PickWork, дерево и MCP: открытая задача без активных дочерних сущностей и без блокирующих зависимостей должна иметь состояние ready. Добавить тесты для пустого depends_on, завершённых и удалённых зависимостей, а также для задач с активными потомками.
