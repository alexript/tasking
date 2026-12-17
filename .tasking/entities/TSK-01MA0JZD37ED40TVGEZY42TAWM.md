---
schema: 1
id: TSK-01MA0JZD37ED40TVGEZY42TAWM
kind: task
title: Добавить выбор ACP-агента при нескольких агентах
priority: 30
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:36.9679671Z
updated_at: 2026-12-17T09:09:51.162001272Z
completed_at: 2026-12-17T09:09:51.162001272Z
deleted_at: null
---

PLAN 8.2 конфигурация агентов; при нескольких настроенных ACP-агентах tui/agent.go:81-86 всегда запускает лексикографически первого (sort.Strings(names); agents[names[0]]). Выбор агента из настроек или в момент запуска сессии (fuzzy-выбор, как у зависимостей), показ имени агента на агентском экране; тест выбора через SimulationScreen.
