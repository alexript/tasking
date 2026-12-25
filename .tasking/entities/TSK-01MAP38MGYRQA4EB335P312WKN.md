---
schema: 1
id: TSK-01MAP38MGYRQA4EB335P312WKN
kind: task
title: Tape настроек и тем для главы configuration
priority: 40
parent: STO-01MAP372EFYN7X1JCNWK30K96K
result: 'Создан docs/images/settings.tape по паттерну demo.tape: изолированный XDG/env, проект с тремя сущностями, открытие настроек (s), переключение темы через dropdown (Enter/Down/Enter, видна подсветка опции), смена языка en-US→ru-RU, проход по форме до Save (23 Tab от Locale), сохранение, выход. Сгенерирован settings.gif (vhs v2.0.1, 2 записи: в первой ошибся числом Tab — исправлено и перезаписано). Кадры проверены: тема (catppuccin-mocha), язык (Русский), «Settings saved»; поведение слоёв конфигурации соответствует документации (project override выигрывает у user для theme, CLI флаг — для locale). GIF встроен в docs/configuration.md после вводного абзаца о слоях конфигурации. Коммит 34dbf74.'
created_at: 2026-12-25T07:57:19.774049872Z
updated_at: 2026-12-25T10:32:15.855869661Z
completed_at: 2026-12-25T10:32:15.855869661Z
reopened_at: null
deleted_at: null
---

## Что сделать

Создать docs/images/settings.tape: открытие экрана настроек (s), переключение вкладок, смену темы/языка, сохранение. Вынести соответствующие фрагменты из текущего demo.tape. Сгенерировать docs/images/settings.gif и встроить в docs/configuration.md.

## Проверки

vhs settings.tape проигрывается без сбоев; глава configuration.md показывает gif; показанные настройки соответствуют документированным слоям конфигурации.
