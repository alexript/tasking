---
schema: 1
id: TSK-01MA0K2W9AWEJ82NX4VRSF6SNZ
kind: task
title: Восстанавливать строку подсказок после сообщений и ошибок
priority: 15
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:30:30.8267847Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

PLAN 6.1 «строка подсказок по активным клавишам». tui/forms.go:307-310 setError меняет текст и цвет Status, StatusView.SetText (status.go:20-25) сбрасывает hints=false; SetHints вызывается только в app.go:129 и bindings.go:74. После первой ошибки (конфликт версии, невалидный приоритет, watcher) или сообщения «Settings saved» (settings.go:227) / «External change reloaded» (watch.go:37) подсказки не восстанавливаются никогда. Восстанавливать подсказки через timeout/следующее обновление контекста; тест на восстановление после ошибки через SimulationScreen. Полное доказательство в дочернем баге.
