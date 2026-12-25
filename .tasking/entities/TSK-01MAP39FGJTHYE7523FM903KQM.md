---
schema: 1
id: TSK-01MAP39FGJTHYE7523FM903KQM
kind: task
title: Tape регрессионных планов для главы features
priority: 40
parent: STO-01MAP372EFYN7X1JCNWK30K96K
result: 'Создан docs/images/regression-plans.tape: seed-проект с epic/story/task + persona/scenario, открытие regression browser (g на таске), создание плана (Insert, title/description), работа с кейсами (n — add, Ctrl+D — duplicate, Ctrl+Up — reorder), Ctrl+P — Markdown preview, сохранение (Tab×3 → Save), запуск прогона (r), отметка кейса (n), Ctrl+S — запись summary, h — справка, выход. Сгенерирован regression-plans.gif (vhs v2.0.1; 2 записи: в первой было 2 Tab вместо 3 до списка cases — фокус ушёл на кнопки, ключи протекли в форму; исправлено по inputCapture формы и перезаписано). Кадры проверены: кейсы добавлены/продублированы, «Plan: Checkout regression», «Regression run recorded» со статистикой прогона. GIF встроен в docs/features.md после entity-lifecycle.gif. Коммит 892a8b6.'
created_at: 2026-12-25T07:57:47.410413778Z
updated_at: 2026-12-25T11:04:56.316610728Z
completed_at: 2026-12-25T11:04:56.316610728Z
reopened_at: null
deleted_at: null
---

## Что сделать

Создать docs/images/regression-plans.tape: браузер регрессионных планов (g на task/subtask/bug), создание плана (Insert), дублирование (Ctrl+D), переупорядочивание cases (Ctrl+Up/Down), предпросмотр (Ctrl+P), запись прогона (r, Ctrl+S), справка экрана (h). Вынести третий запуск текущего demo.tape. Сгенерировать docs/images/regression-plans.gif и встроить в docs/features.md.

## Проверки

vhs regression-plans.tape проигрывается без сбоев; глава features.md показывает gif; действия соответствуют текущему regression browser.
