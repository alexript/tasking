---
schema: 1
id: TSK-01MAP38KQ7SJ5SW53MEBH9DH2Q
kind: task
title: Tape жизненного цикла сущностей для главы features
priority: 30
parent: STO-01MAP372EFYN7X1JCNWK30K96K
created_at: 2026-12-25T07:57:18.951606607Z
updated_at: 2026-12-25T07:57:18.951606607Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Создать docs/images/entity-lifecycle.tape: создание сущности через форму (Insert/G), переключение kind, работа с группами (G создать, R переименовать, M назначить), удаление и корзина (Delete, подтверждение, T — корзина, r — восстановление). Вынести соответствующие фрагменты из текущего demo.tape. Сгенерировать docs/images/entity-lifecycle.gif и встроить в docs/features.md.

## Проверки

vhs entity-lifecycle.tape проигрывается без сбоев; глава features.md показывает gif; действия соответствуют текущему TUI.
