---
schema: 1
id: TSK-01MAP38K3Z5JZ0Y6VN8A3JTYEA
kind: task
title: Tape навигации и клавиатуры для главы keyboard-controls
priority: 30
parent: STO-01MAP372EFYN7X1JCNWK30K96K
created_at: 2026-12-25T07:57:18.335174866Z
updated_at: 2026-12-25T07:57:18.335174866Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Создать docs/images/navigation.tape: навигация по дереву (parent/child, expand/collapse, Ctrl+Left/Ctrl+Right для ширины колонок), экран готовой работы (r), экран справки (?). Вынести соответствующие фрагменты из текущего demo.tape. Сгенерировать docs/images/navigation.gif и встроить его в docs/keyboard-controls.md рядом с описанием навигационных привязок.

## Проверки

vhs navigation.tape проигрывается без сбоев; глава keyboard-controls.md показывает gif; запись согласована с фактическими key bindings текущего TUI.
