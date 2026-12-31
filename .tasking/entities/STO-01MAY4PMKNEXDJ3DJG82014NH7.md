---
schema: 1
id: STO-01MAY4PMKNEXDJ3DJG82014NH7
kind: story
title: Интеграция с экраном бизнес-логики
priority: 4000
parent: EPI-01MAY4P9VQF78NPVF5JDMGP8RD
created_at: 2026-12-28T10:56:22.645690425Z
updated_at: 2026-12-31T04:56:56.831861907Z
completed_at: 2026-12-31T04:56:56.831861907Z
reopened_at: null
deleted_at: null
---

Подключить gomacs-виджет к экрану бизнес-логики: LogicEditorScreen отдаёт/принимает содержимое буфера через get/set hooks вместо файлового I/O gomacs; dirty-состояние и курсор синхронизируются с logicBuffer; сохранение через существующий механизм с конфликт-резолюцией storage.Version; Ctrl-S и Shift-Ctrl-S, goto line, outline, goto-definition и session restore работают поверх новой курсорной модели; подсветка Lisp остаётся на chroma-лексере zygomysLexer, но красится через рендер gomacs в цвета темы.
