---
schema: 1
id: TSK-01MAP38KQ7SJ5SW53MEBH9DH2Q
kind: task
title: Tape жизненного цикла сущностей для главы features
priority: 30
parent: STO-01MAP372EFYN7X1JCNWK30K96K
result: 'Создан docs/images/entity-lifecycle.tape: изолированный проект, создание сущности через Insert с переключением kind в открытом dropdown (помеченный > пункт — виден фикс 4974f37), заполнение title/description/priority/parent, сохранение; группы: G создать «Research», R переименовать в «Delivery» (Ctrl+U очистка), M назначить эпик в группу; удаление задачи через Delete + подтверждение, корзина (t), восстановление (r), выход. Сгенерирован entity-lifecycle.gif (27,9 с, ~407 КБ), ключевые кадры проверены: dropdown kind с подсветкой, дерево с группой и созданной задачей, модал подтверждения удаления. Gif встроен в docs/features.md. Поведение сверено с кодом TUI (group_forms.go, group_assignment.go) и keyboard-controls.md. Коммит: 022abcc docs: add entity lifecycle tape and gif to features chapter'
created_at: 2026-12-25T07:57:18.951606607Z
updated_at: 2026-12-25T08:58:57.968213494Z
completed_at: 2026-12-25T08:58:57.968213494Z
reopened_at: null
deleted_at: null
---

## Что сделать

Создать docs/images/entity-lifecycle.tape: создание сущности через форму (Insert/G), переключение kind, работа с группами (G создать, R переименовать, M назначить), удаление и корзина (Delete, подтверждение, T — корзина, r — восстановление). Вынести соответствующие фрагменты из текущего demo.tape. Сгенерировать docs/images/entity-lifecycle.gif и встроить в docs/features.md.

## Проверки

vhs entity-lifecycle.tape проигрывается без сбоев; глава features.md показывает gif; действия соответствуют текущему TUI.
