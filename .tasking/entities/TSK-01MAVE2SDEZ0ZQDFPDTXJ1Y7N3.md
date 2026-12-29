---
schema: 1
id: TSK-01MAVE2SDEZ0ZQDFPDTXJ1Y7N3
kind: task
title: Тесты лимитов и безопасности исполнения
priority: 50
parent: STO-01MARJ6FFNYNDGMANQS2RSTRZK
depends_on:
    - TSK-01MAVE2S3Z1NGZYBM762908MWM
created_at: 2026-12-27T09:42:34.670275477Z
updated_at: 2026-12-29T08:03:33.553039935Z
completed_at: 2026-12-29T08:03:33.553039935Z
reopened_at: null
deleted_at: null
---

Тесты: бесконечная рекурсия, долгий цикл и большой объём данных не приводят к зависанию приложения — срабатывают лимиты и возвращается диагностируемая ошибка; доменные решения остаются детерминированными. Покрытие лимитов и поведения TUI (tcell.SimulationScreen); стандартные test/race/vet/build/coverage проходят. Критерий готовности истории STO-01MARJ6FFNYNDGMANQS2RSTRZK.
