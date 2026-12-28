---
schema: 1
id: TSK-01MAY4QFS61A80NMZ0FT4CAZYY
kind: task
title: Сохранение, session, outline, goto-definition
priority: 4000
parent: STO-01MAY4PMKNEXDJ3DJG82014NH7
depends_on:
    - TSK-01MAY4QF7281WPZ730TYEDTZN7
created_at: 2026-12-28T10:56:50.470245996Z
updated_at: 2026-12-28T10:57:15.402051314Z
completed_at: null
reopened_at: null
deleted_at: null
---

Поверх новой курсорной модели gomacs работают: Ctrl-S/Shift-Ctrl-S и общий SaveAll, сохранение через service.SaveLogicSource с конфликт-резолюцией storage.Version (внешние изменения, recover/discard), goto line, outline (список defn) с переходом по Enter, goto-definition и список ссылок, session restore (logic_session.go) с восстановлением буферов и позиции курсора после рестарта.
