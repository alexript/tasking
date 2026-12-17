---
schema: 1
id: TSK-01MA0JYD3G5P0HTJTBQ22471DT
kind: task
title: Вычислять blocks в tasking://tree и tasking_tree
priority: 30
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:04.2084211Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

PLAN 7.1: Resource сущности возвращает связи. internal/mcpserver/resources.go:118-123 строит EntityView узлов tasking://tree и tasking_tree без вычисления Blocks — тег без omitempty (resources.go:24) даёт "blocks": null, тогда как в ready/get/search вычисляется (resources.go:103). Согласовать вычисление Blocks во всех представлениях, добавить e2e-тест на tree c зависимостями.
