---
schema: 1
id: TSK-01MAY4QEMYVXRBGZRRQVN83AYN
kind: task
title: Маппинг клавиш и InputCapture
priority: 4000
parent: STO-01MAY4PKYNWHAY5W3RE8SSH71H
depends_on:
    - TSK-01MAY4QE882CFHPZT2W5A09A89
result: |-
    Выполнено коммитом `928ca65` (полный хеш `928ca65666dbf876fa8f68d16d59ad3a826f8ed0`).

    Оценка декомпозиции: маппер клавиш и его `InputCapture` обёртка — единая небольшая точка входа ввода в редактор (~210 строк кода + ~290 строк тестов), выполняется атомарно как звено цепочки.

    Что сделано:
    1. Маппинг `tcell.EventKey` → коды клавиш gomacs с сохранением enum и Ctrl/Meta (`internal/gomacs/tcell_input.go` и `term/term.go`):
       - В `term` добавлены явные константы `ModCtrl` (=4) и `ModShift` (=8) в тот же блок `1 << iota`, что и `ModAlt` (=1), `ModMotion` (=2), без изменения их прежних значений.
       - `TCellToTermEvent(ev *tcell.EventKey) term.Event` возвращает `term.Event{Type: term.EventKey, Key: term.Key, Ch: rune, Mod: term.Modifier}`:
         - Сохранение enum `term.Key`: буквенные Ctrl-клавиши (как пришедшие как `KeyCtrlA..KeyCtrlZ`, так и как `KeyRune` с `ModCtrl`, включая macOS/терминалы, отдающие rune с `ModCtrl`) переводятся в точные коды `term.Key` `0x01..0x1A` (`term.KeyCtrlA`..`term.KeyCtrlZ` и др.), `Ch = 0`, так что `ParseTermboxEvent` выдаёт `C-x`; Ctrl-указатели `KeyCtrlLeftSq..KeyCtrlUnderscore` → `0x1B..0x1F`; F1..F12 → точные `term.KeyF1..term.KeyF12` (диапазон `KeyF1 - offset`); Enter/Tab/Esc/Backspace/Backspace2/Delete/Insert/стрелки/PgUp/PgDn/Home/End → соответствующие `term.Key*` константы.
         - Семантика Ctrl/Meta: `tcell.ModAlt` и `tcell.ModMeta` ОБА переводятся в `term.ModAlt` (Meta-префикс `M-` для Alt от терминалов и Meta/Option/Cmd на macOS), а `tcell.ModCtrl` → `term.ModCtrl`. Комбинация Ctrl+Meta даёт `C-M-x` и т.п. При `KeyCtrlA..Z` enum код клавиши сам несёт Ctrl (`ch` при этом игнорируется, поэтому даже `NewEventKey(KeyCtrlX, 0, ModNone)` с `mod=ModNone` корректно даёт `C-x` — проверено тестом).
       - `TCellToKeyString(ev)` вызывает `ParseTermboxEvent(TCellToTermEvent(ev))` — один канонический путь, поэтому `term.Event` (enum) и строка биндинга gomacs всегда согласованы.
       - `termutil.ParseTermboxEvent` расширен минимально и обратно совместимо: сравнение модификатора Alt изменено с `==` на битовое `ev.Mod&term.ModAlt != 0`, добавлена поддержка `ModCtrl` в префиксе спецклавиш (`Ctrl+Enter` → `C-RET`, `Ctrl+Left` → `C-LEFT`, `Ctrl+Alt+Left` → `C-M-LEFT`, `ModCtrl`+`Ch` для прочих rune → `C-!`). Все прежние строки (`RET`, `M-RET`, `C-c`, `C-M-_`, `C-M-@`, `M-SPC`, `f1`/`M-f1` и т.д.) возвращаются точно так же — прежний набор unit-тестов `termutil` проходит без правок.

    2. Политика passthrough навигации TUI и `tview.InputCapture`:
       - `DefaultKeyPassthrough(ev)` возвращает `true` (клавиша НЕ уходит в редактор) для:
         - `Tab` и `Backtab` (в том числе `Shift+Tab`, который tcell нормализует в `KeyBacktab`) — переключение полей и вкладок TUI (`Tab/Backtab cycle through open file tabs` в логике Tasking);
         - `Esc` (`KeyEsc`/`KeyEsc` — один символ `KeyESC` в tcell, дубля case нет) — закрытие экранов/форм/выпадающих списков TUI;
         - навигационных клавиш (`IsTuiNavigationKey`: Tab/Backtab, стрелки Up/Down/Left/Right, Home/End/PgUp/PgDn) с модификатором `ModAlt` ИЛИ `ModMeta` — в частности `Alt+Left`/`Alt+Right` (и `ModMeta` эквиваленты), которые использует история навигации экранов логики Tasking.
       - `Alt`/`Meta` + обычная буква/символ (`M-x`) НЕ попадает под passthrough — передаётся в редактор с корректной строкой `M-x` (Emacs Meta не сломан).
       - `KeyInputHandler` (`NewKeyInputHandler(machine)`, при `nil` берёт `DefaultInputMachine()`):
         - `InputCapture(ev *tcell.EventKey) *tcell.EventKey` — точная сигнатура `tview.InputCapture`: для passthrough возвращает исходное `ev` неизменным (та же ссылка), для остальных клавиш кормит `machine.HandleEvent(TCellToTermEvent(ev))` (по одному событию, неблокирующе) и возвращает `nil`, чтобы дефолтный обработчик tview виджета не перехватил клавишу повторно. Синхронный `afterKey` хук опционален и документированно не должен вызывать блокирующий `QueueUpdateDraw` изнутри цикла событий.
         - `SetExtraPassthrough(fn)` позволяет адаптеру передать дополнительные глобальные клавиши TUI (например `Ctrl+C` выход приложения — проверено тестом: по умолчанию `C-c` идёт редактору, с предикатом `Ctrl+C` возвращается TUI).
         - `AttachToBox(box *tview.Box)` устанавливает `box.SetInputCapture(h.InputCapture)`.
       - `InputMachine.CancelPrompt()` и вынесенный общий `finishSession`: отменяет текущий промпт (минибуфер с `DefVal` и `Cancelled=true`, yes/no с ошибкой `user cancelled`, choice с `Def`, key с `""`, пейджер закрывается), очищает состояние машины и будит ожидающий воркер через `doneCh`. Имеет защиту `if m.session != sess` от двойного завершения (повторный `CancelPrompt` безопасен). Если TUI закрывает виджет по Esc, адаптер может вызвать `CancelPrompt()` и не оставить воркер зависшим.

    3. Тесты (`internal/gomacs/tcell_input_test.go`, новые 7 тестов, прошли 10 раз подряд под `-race`):
       - `TestTCellToKeyStringAndEnumMapping` — 18 случаев: plain rune, Ctrl rune и Ctrl enum с `ModNone`, Ctrl+Alt (`C-M-x`), Meta через `ModAlt` и macOS `ModMeta`, Alt/Meta+Enter (`M-RET`), Ctrl+Enter (`C-RET`), Ctrl+Left (`C-LEFT`) и Ctrl+Alt+Left (`C-M-LEFT`), F1/F12/F5+Alt, Shift rune, Ctrl+Space (`C-@`). Для каждого проверяются `TCellToKeyString`, значение `term.Key` enum в `TCellToTermEvent` и совпадение `ParseTermboxEvent(term.Event)` с ожидаемой строкой.
       - `TestDefaultKeyPassthroughPolicy` — Tab/Backtab (`Shift+Tab`)/Esc/Alt+Left/Alt+Right/Meta+Right проходят в TUI без касания обычного обработчика редактора; Alt+Tab тоже проходит; `M-x` и через `ModAlt`, и через `ModMeta` захватывается редактором и приходит в его обработчик как `"M-x"`; обычная `a` потребляется; `SetExtraPassthrough` для `Ctrl+C` переключает решение в пользу TUI.
       - `TestInputCaptureInBoxWrapHandlerAndPromptPassthrough` — реальный `tview.Box` через `AttachToBox` и `box.WrapInputHandler(inner)`: `Tab` доходит до внутреннего TUI-обработчика, редакторская клавиша — нет; во время активного минибуфера `Tab` и `Esc` проходят в TUI и НЕ закрывают промпт машины, а буквы и `Enter` через `InputCapture` вводят и завершают промпт.
       - `TestCancelPromptUnblocksWorkerBridge` — `CancelPrompt` будит воркер на `PromptMinibufferSync` и повторный вызов безопасен.
       - `TestKeyInputHandlerWithSimulationScreenWindowsMacModifiers` — через реальный `tcell.SimulationScreen` (`InjectKey` → `PollEvent().(*tcell.EventKey)`): Windows `KeyCtrlS` enum и `KeyRune 's'` с `ModCtrl` → `C-s`; Windows `Shift+Tab` становится `KeyBacktab` и проходит passthrough; macOS Option/`ModAlt` и `ModMeta` на буквах → `M-x`/`M-p` и захватываются редактором; `Ctrl+ModMeta` → `C-M-z`; `ModMeta`+Right (macOS Meta+Right навигация) проходит в TUI.
       - `TestTViewApplicationLoopOnSimulationScreenWithInputCapture` — ЖИВОЙ цикл `tview.Application` с `SetScreen(tcell.NewSimulationScreen)` и `go app.Run()` (с барьером `QueueUpdate` и штатным `Stop()` в cleanup): обычная `a` идёт в обработчик редактора, а последующие `Tab`, `Esc` и `Alt+Left` наблюдаются обработчиком приложения TUI (`app.SetInputCapture`) и НЕ попадают в обработчик редактора; затем `StartMinibuffer` принимает `4`, `2` и `Enter` через `sim.InjectKey` внутри реального цикла `tview` и вызывает `onDone` с `"42"` без блокировки цикла событий.

    Проверки:
    - Целевые тесты пакета под `go test -race ./internal/gomacs/... -count=10` — `rc=0`, 0 DATA RACE.
    - Полные `go vet ./...`, `go test ./... -count=1`, `go build .` по всему репозиторию — прошли (`PHASE1 VET TEST BUILD OK`).
    - `go test -race -p 1 -timeout 20m ./internal/gomacs/... -count=1` — `RACE GOMACS OK`.
    - Покрытие `go test -covermode=atomic -coverprofile=coverage.out ./...` + `scripts/check-coverage.sh` — 79.2% (минимум 60%), `rc=0`; `coverage.out` и `./tasking` удалены. `git status` чистый.
    - Пользовательский экран Tasking ещё не подключён к gomacs (адаптер `LogicEditorScreen` — следующая задача `QF728...` в цепочке, она разблокирована), поэтому docs/tapes/baselines этим коммитом не менялись.
created_at: 2026-12-28T10:56:49.310407553Z
updated_at: 2026-12-31T03:13:58.693731446Z
completed_at: 2026-12-31T03:13:58.693731446Z
reopened_at: null
deleted_at: null
---

Маппинг tcell.EventKey → key-коды gomacs (сохранить их enum и семантику Ctrl/Meta) и подключение через tview InputCapture; Tab/Esc/Alt-клавиши редактора не должны перехватывать навигацию TUI; модификаторы Windows/macOS проверить на SimulationScreen.
