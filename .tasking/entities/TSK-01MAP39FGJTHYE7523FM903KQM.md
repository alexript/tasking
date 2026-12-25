---
schema: 1
id: TSK-01MAP39FGJTHYE7523FM903KQM
kind: task
title: Tape регрессионных планов для главы features
priority: 40
parent: STO-01MAP372EFYN7X1JCNWK30K96K
created_at: 2026-12-25T07:57:47.410413778Z
updated_at: 2026-12-25T07:57:47.410413778Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Создать docs/images/regression-plans.tape: браузер регрессионных планов (g на task/subtask/bug), создание плана (Insert), дублирование (Ctrl+D), переупорядочивание cases (Ctrl+Up/Down), предпросмотр (Ctrl+P), запись прогона (r, Ctrl+S), справка экрана (h). Вынести третий запуск текущего demo.tape. Сгенерировать docs/images/regression-plans.gif и встроить в docs/features.md.

## Проверки

vhs regression-plans.tape проигрывается без сбоев; глава features.md показывает gif; действия соответствуют текущему regression browser.
