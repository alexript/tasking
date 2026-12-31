---
schema: 1
id: TSK-01MAY4QE882CFHPZT2W5A09A89
kind: task
title: Машина состояний вместо PollEvent
priority: 4000
parent: STO-01MAY4PKYNWHAY5W3RE8SSH71H
depends_on:
    - TSK-01MAY4Q511M23YNDD593WQP7E8
result: |-
    Выполнено коммитом `4c23b79` (полный хеш `4c23b7907b8ce6abe927bf9524afa2ef149e0790`).

    Оценка декомпозиции: машина состояний ввода и её состояния промптов тесно связаны (переходы между промптами, общий рендер в экран и общий мост для синхронных вызовов) — выделять части без работающего целого дало бы промежуточные несовместимые коммиты. Задача уже атомарное звено цепочки; выполнена напрямую.

    Что сделано:
    1. Устранение блокирующих циклов опроса событий:
       - В `internal/gomacs/input.go` и `input_machine.go` и `termutil/termutil.go` не осталось ни одного вызова `PollEvent` или цикла ожидания событий (проверено `grep` — 0 совпадений `PollEvent` во всех трёх файлах, включая комментарии).
       - Старые циклические функции промптов (`GetRawChar`, `ChoiceIndex`, `YesNo`/`YesNoCancel`, `PressKey`, `DisplayScreenMessage` и их приватные хелперы) удалены из пакета `termutil` — `termutil` теперь содержит только чистые функции ширины/печати и разбора клавиш. Все промпты переехали в состояния `gomacs`.
       - Три вида прежних блокирующих контуров переведены на машину: основной ввод клавиш (`editorGetKey` / `editorGetKeyNoRefresh` / `getkey` из Lisp), промпты подтверждения (`editorYesNoPrompt` → `YesNoPrompt`), минибуфер `M-x` и все строковые промпты (`EditDynamicWithCallback` → `MinibufferPrompt`), а дополнительно пейджер сообщений (`showMessages` → `MessagePager`), выбор из списка и raw-символ.
    2. Состояния промптов (`internal/gomacs/input_machine.go`):
       - Чистые структуры с явным состоянием и методом `HandleKey(key) bool` (одна клавиша за вызов, `Done`/`Result`):
         - `MinibufferPrompt`: переносит точную логику редактирования из прежнего `EditDynamicWithCallback` (LEFT/RIGHT, C-a/Home, C-e/End, C-d, DEL, C-u, C-y с учётом `Global.Clipboard`, M-DEL/M-d/M-b/M-f, TAB, RET и C-c/C-g с возвратом `DefVal` и callback). Поля `Buffer`, `CursorPos`, `Cursor`, `Offset`, `Done`, `Cancelled`, `Result` живут в состоянии. `Render(screen)` рисует строку промпта на нижней строке региона `screen` (`y-1`) с учётом ширины и смещения и выставляет курсор через `screen.SetCursor`, безопасно для узких виджетов (ограничители циклов смещения).
         - `YesNoPrompt` (`y`/`Y`, `n`/`N`, а при `AllowCancel` также `C-g`/`C-c`/`ESC` с ошибкой отмены; прочие клавиши не закрывают промпт), `ChoicePrompt` (навигация по списку, cancel возвращает `Def`, пустой список безопасен), `KeyPrompt` (фильтр допустимых `Keys` и режим `Raw` для quoted-insert), `MessagePager` (прокрутка и выход по `q`/`C-c`/`C-g`/`RET`, рисует строки сообщений и футер внутри региона виджета).
    3. `InputMachine` — асинхронная неблокирующая машина:
       - Потребляет ровно одно событие за вызов `HandleEvent(term.Event) bool` (клавиши через `ParseTermboxEvent`, мышь через `ParseMouseEvent` в режиме ожидания ключа, `EventResize` вызывает `Render()` и хук `SetResizeHandler` без завершения промпта) или одну строку клавиши через `HandleKey(string) bool`. Внутри нет циклов опроса ввода и ожиданий каналов — методы сразу возвращают управление вызывающему циклу.
       - Промпт хранится в `promptSession` поля машины (`m.State()`, `m.PromptActive()`, `m.MinibufferState()` для инспекции), а `Render()` и автоматический перерендер после каждого шага рисуют промпт в `CurrentScreen()` (регион виджета).
       - Асинхронные стартеры с колбэками продолжения без ожидания: `StartMinibuffer`, `StartYesNo`, `StartChoice`, `StartKeyPrompt`, `StartMessages`. Колбэки `callback` и продолжения `onDone` выполняются ВНЕ мьютекса `m.mu` — колбэк может безопасно сразу стартовать следующий промпт из `onDone` (проверено тестом реентерабельного перехода `minibuffer -> yes/no` без дедлока).
       - Синхронный мост и очередь команд без блокировки event loop tview: существующие синхронные команды и Lisp-функции вызывают прежние `editorPrompt`/`editorYesNoPrompt`/`editorGetKey` и т.д., которые делегируют в `DefaultInputMachine()` (`PromptMinibufferSync`/`PromptYesNoSync` и др.). Эти `*Sync`-методы ждут `<-doneCh` ТОЛЬКО на вызывающей их горутине рабочего воркера. Метод `RunAsync(fn func()) <-chan struct{}` запускает сериализованную очередь команд на одной лениво создаваемой горутине воркера и возвращает канал завершения; `Close()` штатно останавливает воркер (и `RunAsync` после `Close` не блокируется). Так цикл событий tview лишь подаёт события в `HandleEvent`/`HandleKey` и никогда не стоит на ожидании клавиши.
       - Протокол владения сессией (проверен под `-race` и исправлен по его указанию): новая сессия рендерится владельцем ДО публикации в `m.session`; после завершения промпта цикл событий сохраняет результат, снимает `m.session`, очищает строку промпта и вызывает `onDone` ДО сигнала в `doneCh`; сигнал в буферизованный `doneCh` — последнее обращение к сессии со стороны цикла событий, воркер после `<-doneCh` только читает готовый `result` (happens-before через канал). Промежуточный `-race` прогон на ранней версии поймал гонку перерендера старой сессии воркером — после перестройки протокола проведено 50 последовательных прогонов `go test -race -count=50` без единой гонки и падения.
    4. Устранена вложенная блокирующая петля внутри колбэка `M-x`:
       - Прежний `tabCompletedEditorPrompt` при нескольких кандидатах нажимал цикл с синхронным `editorGetKey()` прямо внутри callback промпта — при вызове callback на стороне машины это могло бы заблокировать поток, обрабатывающий события.
       - Теперь `tabCompletedEditorPrompt` использует чистое состояние замыкания (`lastQuery` последнего выданного кандидата, `candidates`, `choice`) и на повторный `TAB` циклически переключает кандидатов прямо в строке минибуфера, а при вводе обычного символа сбрасывает цикл. Вложенного чтения клавиш нет.

    Для следующей задачи `QEMY...` (маппинг `tcell.EventKey` и `tview.InputCapture`): публичные точки подключения — `DefaultInputMachine()` / `SetDefaultInputMachine(m)` и инстанс-методы `HandleEvent(term.Event)`, `HandleKey(string)`, `SetNormalKeyHandler(fn func(string))` (обычные клавиши вне промпта уходят в `onKey` вне локов машины — адаптер сможет ставить их в `m.RunAsync` для `RunCommandForKey`), `SetRenderHook` и `RunAsync`.

    Тесты и проверки:
    - Новый `internal/gomacs/input_machine_test.go` (11 тестов, все зелёные под `-race`):
      - Чистые шаги `MinibufferPrompt` (курсор/удаление/C-u/RET/C-g с `DefVal`/накопление callback).
      - Неблокирующий async прогон `StartMinibuffer` → `HandleEvent` по одному событию (каждый вызов < 100 мс) → `RET` → `onDone` запускает вложенный `StartYesNo` без дедлока; yes/no набор ключей, игнор нерелевантной клавиши, отмена `C-g` только при `AllowCancel=true`.
      - Состояния choice (выбор 2-го элемента и cancel в default), key-prompt с фильтром `Keys` и raw-режим, `MessagePager` (скролл не закрывает, `q` закрывает).
      - `TestInputMachineSyncBridgeOnWorkerDoesNotBlockEventLoop`: `RunAsync` возвращается мгновенно, воркер ждёт на первом промпте и не завершается досрочно (проверки `select default`), поток, кормящий `HandleEvent`, тратит < 100 мс на ввод нескольких символов, промпт отрисован на нижней строке виджета; после `RET` воркер переходит ко второму промпту yes/no и завершается с верными результатами (`"hi"`, `true`). Плюс проверка обычного `SetNormalKeyHandler` вне промпта и `Close()` (повторный `RunAsync` после `Close` мгновенно завершается).
      - `TestLegacyPromptHelpersThroughDefaultMachine`: через `DefaultInputMachine` и реальные легаси-обёртки в одной `RunAsync`-команде последовательно проходят `editorPrompt`, `editorGetKey` (событием Enter), `editorYesNoPrompt`, `editorChoiceIndex`, `editorPressKey` — каждое состояние подтверждается из теста, все значения возвращены верно.
      - `TestMCTabCompletionCyclesWithoutNestedKeyReads`: реальный `M-x` TAB-промпт через машину — ввод `al`, два `TAB` переключают буфер на `alpha` и `alpine` без вложенного чтения клавиш, `RET` завершает воркер с `alpine`.
      - `TestInputMachinePromptRendersInsideTCellRegion`: на `tcell.SimulationScreen` 50×20 с `TCellScreen` origin (7,4) и размером 30×10 промпт `Find` рисуется в физической ячейке `(7,13)` (нижняя строка региона), ячейки слева вне региона и ниже региона остаются пустыми, после `RET` строка очищается.
    - Обновлён `termutil_test.go` под пакет без циклических промптов (ширины/печать/коды клавиш покрыты — покрытие `termutil` выросло до 83.1%, `term` 81.0%, пакет `internal/gomacs` вырос с 19.1% до 29.9%).
    - Полные `go vet ./...`, `go test ./... -count=1` и `go build .` по всему репозиторию — прошли (`PHASE1 VET TEST BUILD OK`).
    - `go test -race -p 1 -timeout 20m ./internal/gomacs/... -count=5` — `RACE GOMACS OK` (0 DATA RACE), плюс отдельные 50 повторов машины под `-race` — `rc=0`.
    - Покрытие `go test -covermode=atomic -coverprofile=coverage.out ./...` + `scripts/check-coverage.sh` — 79.2% (минимум 60%), `rc=0`. Артефакты покрытия/бинарник удалены, `git status` чистый. Пользовательский TUI Tasking пока не подключён (подключение InputCapture — следующая задача `QEMY...`), поэтому docs/tapes/baselines не менялись.
created_at: 2026-12-28T10:56:48.904969632Z
updated_at: 2026-12-31T02:54:11.368016551Z
completed_at: 2026-12-31T02:54:11.368016551Z
reopened_at: null
deleted_at: null
---

Переписать три блокирующих цикла termbox.PollEvent в input.go (основной цикл, yes/no промпты, минибуфер M-x) как асинхронную машину состояний: gomacs не тормозит горутину ввода, а потребляет события по одному; промпты живут в состоянии и рендерятся в регионе виджета; без блокировки event loop tview.
