---
schema: 1
id: TSK-01MB3GY8TJQECH0TKX4N44X67A
kind: task
title: Видимость выделения в списках/дереве при NO_COLOR (Colors()==0)
priority: 40
parent: STO-01MAP372EFYN7X1JCNWK30K96K
result: |-
    Выполнено и закоммичено коммитом `a205c7f` (`fix(tui): highlight selection with reverse and bold on monochrome screens`). Выделение на `NO_COLOR` / `Colors()==0` теперь видно и в дереве, и во всех `tview.List`, и в формовых списках / списке опций DropDown. В цветном режиме и на цветном `SimulationScreen` ничего не меняется.

    ## Разбор механизма и выбранное решение
    - `tcell` `tScreen.sendFgBg` при `Colors()==0` (`NO_COLOR` или терминал без цвета) игнорирует цвет фона и ориентируется только на яркость `fg`: белый → `attr` без изменений, чёрный → `attr ^ AttrReverse`. Стиль выделения дерева `treeSelectedStyle` имел светлый `PrimaryTextColor` на фоне `MoreContrastBackgroundColor` — фон выделения терялся, fg маппился в белый → reverse не получался (проверено реальным ANSI: в потоке был только `SGR 1` и ни одного `SGR 7`). Дефолтный `tview.List` с тёмным fg уже получал reverse от luminance-пути, а списки/формы со светлым fg (например light-тема или кастомный `SetSelectedTextColor`) — теряли.
    - Решение: при монохромном экране применять единый стиль выделения `monochromeSelectionStyle()` = `StyleDefault.Foreground(ColorDefault).Background(ColorDefault).Reverse(true).Bold(true)`. У `ColorDefault` нет бита `ColorValid` (`Valid() == false`), поэтому `sendFgBg` в ветке `if !fg.Valid()` возвращает `attr` дословно — терминал гарантированно получает и `AttrReverse` (`ti.Reverse`, SGR `7`), и `AttrBold` (`ti.Bold`, SGR `1`) независимо от цветов темы и сдвига яркости. Комбинация reverse+bold надёжно отличает выбранную строку и при использовании одного только SGR-атрибута, и от жирных заголовков.
    - Критерий монохромности — `screen.Colors() == 0` (`isMonochromeScreen`), а НЕ `os.Getenv("NO_COLOR")` напрямую. Это важно: MCP-сервер/оболочка могут быть запущены с `NO_COLOR=1` в окружении, но UX-сессии идут на цветном `tcell.SimulationScreen` (`Colors() == 256`) — по env-признаку мы бы ошибочно перекрасили UX-снимки и сломали цветные baselines. Через `screen.Colors()==0` покрываются и `NO_COLOR`, и терминалы без поддержки цвета без переменной окружения, а `SimulationScreen` остаётся в цвете.

    ## Что изменено (централизация)
    - Новый `internal/tui/no_color_style.go`:
      - `monochromeSelectionStyle()`, `isMonochromeScreen(screen)` (`screen != nil && screen.Colors() == 0`), `applyMonochromeListStyle(list)` (`SetSelectedStyle` + `SetHighlightFullLine(true)` в монохроме).
      - Метод `(a *App) newList() *tview.List` — регистрирует списки в `a.lists` на `App` (без глобального реестра, чтобы не утекать спискам между App-экземплярами и тестами) и `(a *App) applyMonochromeStyles(screen)` — при `Colors()==0` ставит монохромный стиль выделения всем спискам из `a.lists` (включая формовые списки `Cases` регрессионного плана, `CriteriaForm`/`FixtureForm` списки, Trash, документы, зависимости, UX-списки и т.д.) и всем узлам дерева `a.nodes`. Вызов подключён в существующий `Application.SetBeforeDrawFunc` в `App.Run` рядом с `checkScreenColors` — поэтому стиль применяется ПЕРЕД каждым кадром уже ПОСЛЕ любых `ApplyPreferences`/`SetSelectedTextColor` переопределений цвета и не сбрасывается ими.
    - Все 23 продуктовых вызова `tview.NewList()` в `internal/tui` (вне тестов) переведены на `a.newList()` / `app.newList()` / `s.app.newList()` / `f.app.newList()` (для `newLogicOutline` добавлен параметр `app *App`, оба вызывателя передают `s.app`). Типы полей и API виджетов не менялись (`*tview.List` как и был). `NewMouseTable` (таблицы) и специализированный logic editor не тронуты — задача про дерево/списки; таблица Ready Work уже эмитила reverse в pty-тесте.
    - Дерево (`internal/tui/tree.go`): в `drawFixedColumns` перерисовка полосы выбранного узла на монохромном экране ставит `monochromeSelectionStyle()` на все ячейки строки до скроллбара (сплошная полоса reverse+bold). Наряду с обновлением `a.nodes` в хуке покрывает все режимы раскладки.
    - Открытый список опций DropDown (`internal/tui/dropdown.go`): в `dropDownView.Draw` при монохромном `screen` `selectedStyle` для `SetListStyles` и `drawSelectionMarker` заменяется на `monochromeSelectionStyle()` — выбранная опция в открытом списке тоже выделяется reverse+bold, маркер `>` остаётся согласован с тем же `selectedStyle`.

    ## Проверки
    1. Реальный ANSI-вывод `tScreen` в pty с `NO_COLOR=1`, `TERM=xterm-256color` (разбор CSI/SGR в сетку ячеек с атрибутами reverse/bold на финальном бинарнике `a205c7f`):
       - Главное дерево после перемещения выделения (`n`): в ANSI-потоке присутствует `\x1b[7m` (`SGR 7`), выделенная строка имеет **118 ячеек с reverse** (и bold), остальные строки дерева — **0 ячеек с reverse** (`[0, 0, 0]`).
       - Список Корзины (`tview.List`, 2 удалённые задачи, `t` затем Down): в потоке есть `SGR 7` и `SGR 1`; выделенная строка (`Deleted two`) — **118 ячеек с reverse**, соседняя строка (`Deleted one`) — **0 ячеек с reverse**.
    2. Юнит/компонентные тесты (`internal/tui/no_color_style_test.go`, проходят под `-race`):
       - `TestMonochromeSelectionStyleHasReverseAndBoldOnDefaultFG` — флаги `AttrReverse`/`AttrBold` и `ColorDefault` fg.
       - `TestTreeSelectionVisibleOnMonochromeScreenAndUnchangedOnColor` — SimulationScreen с обёрткой `Colors()==0` на **120×40 и 80×24**: выделенная строка дерева reverse+bold, соседняя строка без reverse; на обычном SimulationScreen (`Colors()==256`) выделенная строка дерева НЕ получает reverse-переопределений.
       - `TestListsAndDropDownSelectionOnMonochromeScreen` — `a.newList()` после переопределения `SetSelectedTextColor` всё равно выделяет выбранный пункт reverse+bold при монохромном экране и оставляет невыбранный пункт без reverse; открытый список DropDown выделяет выбранную опцию reverse+bold.
    3. Цветной режим и UX baselines: пакет `go test ./internal/tui -count=1` прошёл целиком; полный `go test ./...` зелёный. На пересобранном и перезапущенном MCP-сервере (`server_stale=false`, commit `a205c7f`) выполнен `tasking_ux_replay` baseline `tree-navigation` → `RPT-01MB3SZ5HS1KJ7EBC3QFAHJ6N2` (`goal_achieved=true` = source, 12/12 критериев `same=true`) и `tasking_ux_compare` (`new=[]`, `regressed=[]`, `fixed=[]`, `incompatibilities=[]`, `goal_changed=false`, все `delta` = 0). Цветные UX-снимки не изменились, baselines не трогались. Tape/GIF также не менялись — цветные GIF снимаются с `unset NO_COLOR` (`Colors()` полный) и визуально не затронуты.
    4. Стандартные проверки: `gofmt`, `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .` — все прошли. Временные бинарники удалены, `git status` чистый.
created_at: 2026-12-30T13:06:27.794015931Z
updated_at: 2026-12-30T15:44:59.615480443Z
completed_at: 2026-12-30T15:44:59.615480443Z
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
