---
schema: 1
id: TSK-01MAY4Q5FCYJTQPNVKPEMAHZKN
kind: task
title: Интерфейс экрана + реализация на tcell
priority: 4000
parent: STO-01MAY4PK81C7ZPQY8W2V8XM7GF
depends_on:
    - TSK-01MAY4Q511M23YNDD593WQP7E8
created_at: 2026-12-28T10:56:39.916219233Z
updated_at: 2026-12-28T10:57:05.972584028Z
completed_at: null
reopened_at: null
deleted_at: null
---

Ввести в internal/gomacs интерфейс экрана (размер, SetCell, Clear/Flush-эквиваленты) вместо прямых termbox-вызовов; реализовать поверх gdamore/tcell/v2 с origin+clip-rect, чтобы весь вывод ложился в регион виджета внутри tview (не во весь экран); убрать nsf/termbox-go и japanoise/termbox-util из go.mod; go-runewidth уже есть в проекте.
