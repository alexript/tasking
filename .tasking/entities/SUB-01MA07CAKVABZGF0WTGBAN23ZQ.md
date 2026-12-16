---
schema: 1
id: SUB-01MA07CAKVABZGF0WTGBAN23ZQ
kind: subtask
title: Исправить направление фильтра blocks
priority: 10
parent: TSK-01MA07999JBAVTDTN3M8H93KBV
created_at: 2026-12-16T20:05:57.499531125Z
updated_at: 2026-12-16T21:13:25.3500223Z
completed_at: 2026-12-16T21:13:25.3500223Z
deleted_at: null
---

В internal/query/filter.go условия DependsOn и Blocks одинаково проверяют containsID(entity.DependsOn, filter.*). Для Blocks это неверное направление: blocks=X должен возвращать сущности Y, для которых X содержит Y в depends_on, то есть сущности, блокируемые текущей.

Реализовать обратный поиск связей, желательно через Blocks-индекс. Добавить тест с цепочкой A depends_on B: Filter{DependsOn:B} возвращает A, Filter{Blocks:A} возвращает B, а Filter{Blocks:B} не возвращает A. Проверить то же через tasking_search.
