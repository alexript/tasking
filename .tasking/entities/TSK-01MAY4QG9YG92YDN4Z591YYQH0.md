---
schema: 1
id: TSK-01MAY4QG9YG92YDN4Z591YYQH0
kind: task
title: Подсветка Lisp на chroma в рендере gomacs
priority: 4000
parent: STO-01MAY4PMKNEXDJ3DJG82014NH7
depends_on:
    - TSK-01MAY4QF7281WPZ730TYEDTZN7
result: |-
    Выполнено напрямую как атомарное звено ранее декомпозированной цепочки встраивания gomacs (prio 4000). Коммит: f2f1304963e65b75269975b1497023d996479bee (обновление документа плана автокоммитом сервера: 01a9087).
    1) Подсветка в рендере gomacs без zyedidia/highlight (её нет ни в go.mod/go.sum, ни в коде): syntaxHighlighter в internal/gomacs/syntax.go получает LineTokenizer и TokenColorFunc через экспортированный метод EditorBuffer.SetSyntaxColorizer(fileType, tokenize, color) и tokenise'ит весь текст буфера целиком — контекст многострочных /* ... */ комментариев и строк сохраняется между строками. Цвета tcell.Color конвертируются через Hex() в RGB-атрибуты term.Attribute (новый флаг term.AttrRGB = 1<<24, RGBAttribute/RGBFromAttribute в internal/gomacs/term/term.go), при Hex()<0 используется term.ColorDefault. EditorRow.SyntaxColors индексируется по рунам row.Render с точным разворачиванием табов (rowUpdateRender теперь и в SetTextContent, nextTabStop защищён от Tabsize<=0) — позиции не смещаются на UTF-8/кириллице и табах.
    2) Отрисовка: EditorRow.Print и PrintWCursor берут цвет через syntaxColorAt от рунового индекса суффикса ts в row.Render — работает и полная строка, и горизонтальная обрезка, и MemoryScreen, и TCellScreen. Global.NoSyntax и выделение региона (AttrReverse) сохраняют приоритет. tcellColor в screen.go декодирует AttrRGB в tcell.NewRGBColor. SetTextContent и операции редактирования (Highlight/ReHighlightLine/HighlightMatches) автоматически пересчитывают цвета.
    3) Интеграция с tui и theme: chroma-лексер zygomysLexer и tokeniseLisp остаются в internal/tui/lisp_lexer.go / lisp_highlight.go; адаптер internal/tui/logic_gomacs_adapter.go (configureGomacsLispHighlight в reconcileGomacsTabs) передаёт tokeniseLisp и переиспользует lispTokenColor(tokenType, s.app.ColorTheme) через замыкание — переключение темы подхватывается при следующем пересчёте без перепривязки. Все типы chroma (Keyword, LiteralString, LiteralNumber, Comment, Punctuation/Operator, NameBuiltin/NameOther, Error) маппятся в theme.Theme, включая Error -> colors.Error. Видимый виджет Area и существующие simulation-тесты подсветки не менялись и зелёные (замена виджета — на этапе TP33).
    4) Тесты: internal/gomacs/syntax_highlight_test.go (RGB round-trip и tcellStyle AttrReverse, цвета Keyword/String/Comment/Punctuation/Error и UTF-8 кириллица в MemoryScreen через Print/PrintWCursor, многострочный комментарий, горизонтально обрезанный суффикс, NoSyntax и region reverse); internal/tui/logic_gomacs_highlight_test.go (TCellScreen поверх tcell.SimulationScreen с origin (3,2): реальные токены zygomysLexer красятся цветами theme.Theme, многострочный комментарий Muted, Error через lispTokenColor -> colors.Error, смена темы в app.ColorTheme). Проверки: go vet ./... (rc=0), полный go test ./... -count=1 (rc=0), go build . (rc=0), go test -race ./internal/gomacs/... ./internal/state (rc=0), go test -race ./internal/tui -run 'TestLogic|TestHighlight|TestZygomys|TestContrast' (rc=0), покрытие 79.4% при пороге 60% (check-coverage.sh rc=0).
created_at: 2026-12-28T10:56:51.006996488Z
updated_at: 2026-12-31T04:56:56.831781305Z
completed_at: 2026-12-31T04:56:56.831781305Z
reopened_at: null
deleted_at: null
---

Подсветка Lisp: оставить chroma-лексер zygomysLexer (internal/tui/lisp_lexer.go), но красить через рендер gomacs — маппинг типов токенов chroma на цвета theme.Theme (переиспользовать lispTokenColor), включая цвет Error для некорректных токенов; без zyedidia/highlight.
