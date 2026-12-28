---
schema: 1
id: DOC-01MAY4RS8FD2WDZN24W5SK82AJ
title: 'Оценка: gomacs как внутренний пакет (исследование и план)'
entity_id: EPI-01MAY4P9VQF78NPVF5JDMGP8RD
created_at: 2026-12-28T10:57:32.943297914Z
updated_at: 2026-12-28T10:57:32.943297914Z
deleted_at: null
---

# Оценка варианта «gomacs как внутренний пакет»

## Контекст

Решение о замене самописного редактора бизнес-логики (`internal/tui/logic_editor.go`, `tview.TextArea` + chroma-подсветка) на emacs-подобный редактор принято на основании исследования экосистемы Go (2026-12-28): зрелой встраиваемой библиотеки с emacs-редактированием нет; micro неимпортируем (`internal/` + свой fork tcell); bubbles/textarea — Bubble Tea без tcell-бэкенда и без kill ring; emacs-клоны в Go — экранные приложения.

## Что такое gomacs

- https://github.com/japanoise/gomacs — emacs-подобный терминальный редактор на Go: kill/yank, registers, rectangles, keyboard macros, isearch, M-x, multiple buffers/windows, встроенный Zygomys (тот же Lisp, что в tasking).
- **Лицензия — MIT** (© chameleon 2017–2022, ixtenu 2022, nsf 2012; nsf — из-за кода godit/termbox). GitHub показывает «Other», но LICENSE в репо — полный текст MIT. Fork/вендоринг легален при сохранении нотиса.
- Апстрим мёртв: последний коммит 2024-04, ~29 звёзд, автор ищет мейнтейнеров. Вывод: вендоринг снапшота = вы становитесь upstream.

## Размер и структура

- ~10 857 строк Go всего, из них 4 104 — сгенерированный `bindata.go`; рукописный код ~6.7K.
- Плоская структура, всё `package main`: `main.go` (805), `lisp.go` (803, Zygomys v5), `commands.go` (693), `region.go` (566), `nav.go` (548), `input.go` (413), `window.go` (397), `render.go` (260), `undo.go` (257), `word.go` (232) и др.
- Состояние почти централизовано: `var Global EditorState` + `var Emacs *CommandList` — не россыпь глобалов.
- Есть тесты: `region_test.go`, `undo_test.go`, `word_test.go`.
- Слой termbox тонкий: прямых вызовов `SetCell/Clear/Flush/PollEvent` всего ~19; сосредоточены в `render.go`, `syntax.go`, `input.go`, `window.go`, `mouse.go`, `main.go`, `suspend_posix.go`.
- Зависимости: `nsf/termbox-go`, `japanoise/termbox-util`, `glycerine/zygomys v5.1.2+incompatible`, `zyedidia/highlight`, `configdir`, `go-homedir`, `go-shellquote`, `go-runewidth`.

## План (см. задачи эпика)

1. Импорт неизменённого снапшота в `internal/gomacs` одним коммитом с LICENSE-нотисом; вырезать `bindata.go`, `syntax_files`, `dired.go`, `shell.go`, `suspend*.go`; `package main` → `internal/gomacs`.
2. Termbox → tcell v2: интерфейс экрана с origin+clip-rect, чтобы рисовать в регионе tview.
3. Три блокирующих цикла `PollEvent` → асинхронная машина состояний, питаемая из tview `InputCapture` (маппинг `tcell.EventKey` → key-коды gomacs).
4. Интеграция с `LogicEditorScreen`: буферы get/set hooks, dirty/курсор, сохранение с конфликт-резолюцией `storage.Version`, session restore, outline, goto-definition; подсветка остаётся на chroma (`zygomysLexer`), красится через рендер gomacs.
5. lisp.go: миграция zygomys v5→v9 или осознанное вырезание (это скриптинг редактора, не бизнес-логика tasking).
6. Тесты (simulation screen), coverage ≥ 60%, docs/tape/UX baselines.

## Риски

- Сопровождение форка полностью на проекте (апстрим мёртв).
- Kilo-родословная кода: учебный стиль, юникодные кромки.
- Мышь и промпт-циклы — нетривиальная переделка под tview.
- Tab/Esc-конфликты с навигацией TUI.

## Источники

- Клон снапшота: https://github.com/japanoise/gomacs (проверка LICENSE, go.mod, LOC, termbox-вызовы).
- micro: https://github.com/micro-editor/micro, issue #1902 («use micro as a library?» — ответ мейнтейнера: fork it).
- bubbles/textarea: https://github.com/charmbracelet/bubbles (DefaultKeyMap — emacs-ные, но рендер ultraviolet, нет kill ring).
- tview TextArea: https://github.com/rivo/tview/blob/master/textarea.go (частичные emacs-клавиши, C-y = redo, нет kill ring/isearch).
- godit: https://github.com/nsf/godit (MIT, termbox), gemacs: https://github.com/glycerine/gemacs (MIT, хакнутый tcell, заброшен).
