---
schema: 1
id: TSK-01MAY4QG9YG92YDN4Z591YYQH0
kind: task
title: Подсветка Lisp на chroma в рендере gomacs
priority: 4000
parent: STO-01MAY4PMKNEXDJ3DJG82014NH7
depends_on:
    - TSK-01MAY4QF7281WPZ730TYEDTZN7
created_at: 2026-12-28T10:56:51.006996488Z
updated_at: 2026-12-28T10:57:15.826650882Z
completed_at: null
reopened_at: null
deleted_at: null
---

Подсветка Lisp: оставить chroma-лексер zygomysLexer (internal/tui/lisp_lexer.go), но красить через рендер gomacs — маппинг типов токенов chroma на цвета theme.Theme (переиспользовать lispTokenColor), включая цвет Error для некорректных токенов; без zyedidia/highlight.
