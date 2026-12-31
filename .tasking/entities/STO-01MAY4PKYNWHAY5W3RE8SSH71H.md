---
schema: 1
id: STO-01MAY4PKYNWHAY5W3RE8SSH71H
kind: story
title: Асинхронный ввод вместо PollEvent
priority: 4000
parent: EPI-01MAY4P9VQF78NPVF5JDMGP8RD
created_at: 2026-12-28T10:56:21.973873697Z
updated_at: 2026-12-31T03:13:58.695983488Z
completed_at: 2026-12-31T03:13:58.695983488Z
reopened_at: null
deleted_at: null
---

Перевести три блокирующих цикла termbox.PollEvent в input.go (основной цикл, yes/no промпты, M-x/минибуфер) в асинхронную машину состояний редактора: события приходят из tview InputCapture (маппинг tcell.EventKey → key-коды gomacs), промпты рендерятся внутри региона виджета без блокировки event loop tview. Перехват Esc/Tab не должен ломать навигацию TUI.
