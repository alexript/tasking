---
schema: 1
id: TSK-01MAVE0T6A0N4AQD6AFN26KPPH
kind: task
title: Прототип подсветки lisp и выбор решения (femto/chroma)
priority: 20
parent: STO-01MAPSTYCTTXVT8NHC5VM19Z0E
depends_on:
    - TSK-01MAVE0ST5TTZSTPDFATADZHHK
result: 'Прототип реализован в internal/tui/lisp_highlight.go, выбор зафиксирован: Chroma v2.20.0 (коммит 8535941). highlightLisp использует лексер CommonLisp и Coalesce, напрямую преобразует токены в tview color tags из semantic colors активной темы (comments=Muted, strings=Highlight, numbers=SecondaryTextColor, keywords/functions=Accent, punctuation=GraphicsColor, lexer errors=Error) и экранирует исходник через tview.Escape. ANSI-форматтер и глобальная тема Chroma не применяются. Chroma переведена из транзитивных в прямые зависимости без смены версии; femto не подключается, поскольку существующий лексер закрыл требования прототипа. Тесты internal/tui/lisp_highlight_test.go проверяют semantic colors для комментариев, строк, чисел, ключевых слов, функций и ошибок, а также безопасное экранирование квадратных скобок. Решение добавлено в план DOC-01MAC8TJ9VF5KXW9BJE899823Z. Проверки go test ./..., go test -race ./..., go vet ./..., go build . прошли.'
created_at: 2026-12-27T09:41:29.930433478Z
updated_at: 2026-12-27T18:04:33.901320605Z
completed_at: 2026-12-27T18:04:33.901320605Z
reopened_at: null
deleted_at: null
---

Прототип подсветки синтаксиса lisp: femto (грамматики lisp/clojure) или chroma через tview.TranslateANSI / ручной маппинг токенов в color tags. Подсветка согласована с активной темой Tasking (semantic colors). Решение о библиотеке зафиксировать по итогам прототипа. Часть истории STO-01MAPSTYCTTXVT8NHC5VM19Z0E.
