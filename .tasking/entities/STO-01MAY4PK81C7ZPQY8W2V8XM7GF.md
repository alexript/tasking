---
schema: 1
id: STO-01MAY4PK81C7ZPQY8W2V8XM7GF
kind: story
title: Портирование терминального слоя на tcell v2
priority: 4000
parent: EPI-01MAY4P9VQF78NPVF5JDMGP8RD
created_at: 2026-12-28T10:56:21.249166614Z
updated_at: 2026-12-31T07:08:01.510801421Z
completed_at: 2026-12-31T07:08:01.510801421Z
reopened_at: null
deleted_at: null
---

Заменить termbox на tcell v2: ввести интерфейс экрана (размер, SetCell, Clear) вместо ~19 прямых termbox-вызовов (render.go, syntax.go, window.go, suspend_posix.go, mouse.go, main.go), реализовать его поверх tcell с origin+clip-rect, чтобы редактор рисовал в пределах своего региона tview, а не во весь экран. Обновить dep go-runewidth (у tasking уже есть), убрать nsf/termbox-go и japanoise/termbox-util.
