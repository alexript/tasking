---
schema: 1
id: TSK-01MA4S8QQZVSX9C5X2SBJSY0MM
kind: task
title: Транзакционный ApplyPriorityChanges
priority: 400
parent: STO-01MA4S6K9AXRB8D1BVTDZP1EWK
created_at: 2026-12-18T14:35:31.967357988Z
updated_at: 2026-12-18T15:20:01.202096687Z
completed_at: null
deleted_at: null
---

Реализовать общий service batch с project lock и expected versions: сначала валидация и staging всех изменений, затем атомарное применение целиком либо откат без частичного diff. Меняются только priority/updated_at фактически изменённых сущностей; повторный Apply идемпотентен, watcher получает детерминированный набор событий после commit.
