---
schema: 1
id: TSK-01MB3GY8TJQECH0TKX4N44X67A
kind: task
title: Видимость выделения в списках/дереве при NO_COLOR (Colors()==0)
priority: 40
parent: STO-01MAP372EFYN7X1JCNWK30K96K
created_at: 2026-12-30T13:06:27.794015931Z
updated_at: 2026-12-30T13:06:27.794015931Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема (подтверждено экспериментально 2026-12-30 в рамках TSK-01MAXYQKF9SZD19RGG8MFC4V7S)

При `NO_COLOR=1` (tcell `Colors()==0`, реальный сценарий для терминалов без цвета и CI) пользователь не видит выделение текущей строки в списках и дереве.

Эксперимент: запуск TUI в pty с `NO_COLOR=1`, `TERM=xterm-256color`, нажатие `n` на главном экране — весь ANSI-вывод содержит только SGR-параметр `1` (bold). Ни цветовых SGR (`38;…`, `48;…`), ни обратного видео (`SGR 7` / `AttrReverse`) не эмитится.

Причина: `tcell.tScreen.sendFgBg` (tscreen.go:416-433 в v2.13.10) при `Colors()==0` смотрит только на яркость `fg` (маппинг на ColorBlack/ColorWhite: белый → attr без изменений, чёрный → `attr ^ AttrReverse`) и игнорирует цвет фона выделения (`BackgroundColor` / `Accent`). Стили выделения, построенные в основном на смене фона (или на светлом foreground), при `Colors()==0` теряют фон и не получают reverse-video.

## Что сделать

Обеспечить видимое выделение (reverse-video `tcell.AttrReverse` и/или жирность/маркер) в дереве, tview.List и формовых списках, когда цвета отключены (`Colors()==0` / `NO_COLOR`), не ломая обычные цветные темы. Учесть путь tcell luminance/reverse-video и стили `SelectedTextColor`/`SelectedBackgroundColor` (`internal/tui/presentation.go`, theme.Styles, tview.Tree/List).

## Проверки

- pty-тест или SimulationScreen + проверка реального ANSI-вывода tScreen при `NO_COLOR=1`: у выделенной строки есть отличимый атрибут (reverse/bold/маркер), отсутствующий у соседних строк.
- Обычные темы (цветной режим) визуально и по тестам не меняются без необходимости; стандартные gofmt, go test ./..., go vet ./..., go build .
