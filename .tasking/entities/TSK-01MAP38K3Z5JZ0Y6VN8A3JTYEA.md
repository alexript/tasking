---
schema: 1
id: TSK-01MAP38K3Z5JZ0Y6VN8A3JTYEA
kind: task
title: Tape навигации и клавиатуры для главы keyboard-controls
priority: 30
parent: STO-01MAP372EFYN7X1JCNWK30K96K
result: 'Создан docs/images/navigation.tape: изолированный проект, запуск TUI, навигация по дереву (n — к первому ребёнку, u — к родителю, Space — свернуть/развернуть ветку, Ctrl+Left/Ctrl+Right — collapse/expand), экран готовой работы (r), экран справки (?), выход. Сгенерирован navigation.gif (27,4 с, ~232 КБ), ключевые кадры проверены: ready work и help открываются. Gif встроен в docs/keyboard-controls.md сразу после таблицы навигационных привязок. Согласовано с фактическими key bindings (документированы в той же главе). Коммит: 62cefb4 docs: add navigation tape and gif to keyboard controls chapter'
created_at: 2026-12-25T07:57:18.335174866Z
updated_at: 2026-12-25T08:50:01.42753632Z
completed_at: 2026-12-25T08:50:01.42753632Z
reopened_at: null
deleted_at: null
---

## Что сделать

Создать docs/images/navigation.tape: навигация по дереву (parent/child, expand/collapse, Ctrl+Left/Ctrl+Right для ширины колонок), экран готовой работы (r), экран справки (?). Вынести соответствующие фрагменты из текущего demo.tape. Сгенерировать docs/images/navigation.gif и встроить его в docs/keyboard-controls.md рядом с описанием навигационных привязок.

## Проверки

vhs navigation.tape проигрывается без сбоев; глава keyboard-controls.md показывает gif; запись согласована с фактическими key bindings текущего TUI.
