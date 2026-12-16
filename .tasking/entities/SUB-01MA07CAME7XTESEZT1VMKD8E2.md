---
schema: 1
id: SUB-01MA07CAME7XTESEZT1VMKD8E2
kind: subtask
title: Сортировать по числу активных блокирующих зависимостей
priority: 20
parent: TSK-01MA07999JBAVTDTN3M8H93KBV
created_at: 2026-12-16T20:05:57.518601391Z
updated_at: 2026-12-16T20:05:57.518601391Z
completed_at: null
deleted_at: null
---

PLAN.md 5.3 требует сортировку по количеству блокирующих зависимостей. internal/query/sort.go использует len(entity.DependsOn), учитывая завершённые и удалённые связи, поэтому порядок не отражает фактическую блокировку.

Вычислять количество через domain.BlockedDependencies с учётом отсутствующих, незавершённых и удалённых зависимостей. Сохранить детерминированный ID tie-breaker и направление descending. Добавить тесты, где у сущности много завершённых зависимостей, но нет активных блокеров.
