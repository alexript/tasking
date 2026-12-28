---
schema: 1
id: SUB-01MAXWKHW0CS0E5J5YWNKKFZ1Y
kind: subtask
title: Собственный chroma-лексер для диалекта zygomys
priority: 20
parent: TSK-01MAVE0TP8F5M7J5M370F9E9QF
result: 'Добавлен собственный chroma RegexpLexer `zygomysLexer`; tokeniseLisp использует его через прежний Coalesce/semantic color pipeline без новых зависимостей. Правила поддерживают `//` и `/* */` комментарии, обычные строки с escapes и ограничением незавершённой строки концом строки, многострочные backtick-строки, числа, zygomys keywords/constants/builtins, `()[]{}` и операторы, включая `;` и `''` без CL-специфики. Unit-тесты покрывают A–H: все слова/кавычки/`;`/Unicode внутри `//` остаются одним CommentSingle; блочный комментарий; незавершённая строка не окрашивает следующую строку; скобки отделены от имён; backtick; `;`/`''` не comment/string/error. Все 7 встроенных файлов дополнительно проверяются на отсутствие Error и корректные `//` комментарии. Старые viewer/editor тесты переведены с `;` на `//`. Коммит 6d8b4b0 (`fix(tui): highlight zygomys syntax with dedicated lexer`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-28T08:34:52.928340111Z
updated_at: 2026-12-28T08:50:43.861634183Z
completed_at: 2026-12-28T08:50:43.861634183Z
reopened_at: null
deleted_at: null
---

Заменить CommonLisp в tokeniseLisp на собственный chroma RegexpLexer: `//` и `/* */` комментарии, построчные незавершённые строки, backtick-строки, скобки/операторы и ключевые слова zygomys. Добавить unit-тесты A–H из исходного бага, включая стабильность хвоста буфера и отсутствие случайной раскраски внутри комментариев.

<!-- tasking-decompose:fingerprint=1108b6cc1a6ba4fe9d102a130eb62c6e6565d7fb7882aed43490cc8abfc2d4ff:index=0 -->
