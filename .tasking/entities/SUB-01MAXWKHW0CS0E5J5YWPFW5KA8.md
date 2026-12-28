---
schema: 1
id: SUB-01MAXWKHW0CS0E5J5YWPFW5KA8
kind: subtask
title: TUI-регрессии подсветки zygomys
priority: 30
parent: TSK-01MAVE0TP8F5M7J5M370F9E9QF
depends_on:
    - SUB-01MAXWKHW0CS0E5J5YWNKKFZ1Y
result: 'Добавлен TestLogicScreensHighlightZygomysAtSupportedSizes для read-only viewer и TextArea editor на 120×40 и 80×24 через tcell.SimulationScreen. Тест проверяет фактические foreground-цвета ячеек после Draw: весь `//` комментарий, включая CL keywords, кавычки, `;` и Unicode тире, имеет Muted; `[]` — GraphicsColor; backtick-строка — Highlight; после незавершённой строки на предыдущей строке `defn` остаётся Accent, а закрытая строка — Highlight. Коммит 888b26d (`test(tui): cover zygomys highlighting on simulated screens`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-28T08:34:52.928340111Z
updated_at: 2026-12-28T09:01:53.245130563Z
completed_at: 2026-12-28T09:01:53.245130563Z
reopened_at: null
deleted_at: null
---

Обновить lisp_highlight_test.go и добавить проверки viewer/editor через tcell.SimulationScreen на 120×40 и 80×24: комментарии `//` целиком Muted, строки не меняют цвет следующих строк, скобки и backtick-строки используют семантические цвета темы.

<!-- tasking-decompose:fingerprint=1108b6cc1a6ba4fe9d102a130eb62c6e6565d7fb7882aed43490cc8abfc2d4ff:index=1 -->
