---
schema: 1
id: SUB-01MAXWKHW0CS0E5J5YWNKKFZ1Y
kind: subtask
title: Собственный chroma-лексер для диалекта zygomys
priority: 20
parent: TSK-01MAVE0TP8F5M7J5M370F9E9QF
created_at: 2026-12-28T08:34:52.928340111Z
updated_at: 2026-12-28T08:34:52.928340111Z
completed_at: null
reopened_at: null
deleted_at: null
---

Заменить CommonLisp в tokeniseLisp на собственный chroma RegexpLexer: `//` и `/* */` комментарии, построчные незавершённые строки, backtick-строки, скобки/операторы и ключевые слова zygomys. Добавить unit-тесты A–H из исходного бага, включая стабильность хвоста буфера и отсутствие случайной раскраски внутри комментариев.

<!-- tasking-decompose:fingerprint=1108b6cc1a6ba4fe9d102a130eb62c6e6565d7fb7882aed43490cc8abfc2d4ff:index=0 -->
