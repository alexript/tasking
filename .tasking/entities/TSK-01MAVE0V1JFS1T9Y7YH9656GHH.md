---
schema: 1
id: TSK-01MAVE0V1JFS1T9Y7YH9656GHH
kind: task
title: Тесты просмотрщика исходников через SimulationScreen
priority: 40
parent: STO-01MAPSTYCTTXVT8NHC5VM19Z0E
depends_on:
    - TSK-01MAVE0TP8F5M7J5M370F9E9QF
created_at: 2026-12-27T09:41:30.80284164Z
updated_at: 2026-12-27T09:45:32.631818811Z
completed_at: null
reopened_at: null
deleted_at: null
---

Тесты экрана просмотра через tcell.SimulationScreen: видны все три слоя, навигация по файлам, подсветка lisp, согласованная с темой, адаптивность 120×40 и 80×24. Стандартные test/race/vet/build/coverage проходят. Критерий готовности истории STO-01MAPSTYCTTXVT8NHC5VM19Z0E.
