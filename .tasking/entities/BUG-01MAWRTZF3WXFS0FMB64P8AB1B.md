---
schema: 1
id: BUG-01MAWRTZF3WXFS0FMB64P8AB1B
kind: bug
title: Race глобальных infix-таблиц при создании zygomys engine
priority: 10
parent: TSK-01MAVE2VZ1PYAGACWF5X07397Q
created_at: 2026-12-27T22:09:47.491483321Z
updated_at: 2026-12-27T22:09:47.491483321Z
completed_at: null
reopened_at: null
deleted_at: null
---

После добавления автоматической перезагрузки полный `go test -race ./...` показал DATA RACE в zygo.(*Zlisp).InitInfixOps (pratt.go:650) при одновременных вызовах logic.NewWithLimits из разных Service/Reloader. Независимые engine создаются параллельно и изменяют общее глобальное состояние zygomys. Нужна сериализация конструктора во всём internal/logic и конкурентный регрессионный тест.
