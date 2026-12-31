---
schema: 1
id: TSK-01MAY4Q511M23YNDD593WQP7E8
kind: task
title: Переименовать пакет и вырезать непрофильное
priority: 4000
parent: STO-01MAY4PJH61V0NQMJSP74GYACY
depends_on:
    - TSK-01MAY4Q4JSJXM3SSNG1ZBC4BRQ
result: |-
    Выполнено коммитом `3922885` (полный хеш `3922885c886cff1668185c041eb575491db6587b`, 34 файла). Пакет `internal/gomacs` теперь `package gomacs` и полностью собирается целью `go build ./internal/gomacs` (и `go build ./...` по всему репозиторию).

    Оценка декомпозиции: задача уже является атомарным звеном заранее декомпозированной цепочки gomacs (11 связанных зависимостей в `depends_on`), а её единый критерий приёмки — одна локальная сборка `go build ./internal/gomacs` без шести зависимостей — не делится на независимо компилируемые подчасти без промежуточных сломанных коммитов. Выполнена напрямую за одну сессию.

    Что сделано:
    1. Переименование и удаление файлов/связанного кода:
       - Все `.go`-файлы пакета (включая `*_test.go` и `terminal.go`/`terminal_linux.go` с build-тегами) переведены на `package gomacs`.
       - Удалены `dired.go`, `shell.go`, `suspend.go`, `suspend_posix.go` (`bindata.go` и `syntax_files` отсутствовали со шага импорта).
       - В `commands.go` удалены 5 команд (`suspend-emacs`, `dired-mode`, `dired-other-window`, `shell-command`, `shell-command-on-region`); в `lisp.go` удалены 3 внешние shell-функции Lisp (`lispRunExtCmd`, `lispFilterRegion`, `lispFilterBuffer`), их регистрации (`filterbuffer`, `filterregion`, `shellcmd`), определение режима `dired-mode` и 6 стартовых биндингов (`C-z`, `C-x d`, `C-x 4 d`, `M-!`, `M-|`). `LoadUserConfig` сделан пустым мостом (загрузка пользовательского `rc.zy` встроенного редактора отключена).
       - CLI-функция `main()` переименована в `runStandalone()` — неэкспортируемый вход, не конфликтующий с `package gomacs` и не загрязняющий экспортируемую поверхность.
    2. Устранены ВСЕ 6 зависимостей из кода и `go.mod`/`go.sum` (проверено `grep` по коду и `go.mod`): `nsf/termbox-go`, `japanoise/termbox-util`, `uinta-labs/configdir`, `mitchellh/go-homedir`, `kballard/go-shellquote`, `zyedidia/highlight`. В `go.mod` они не добавлялись, ни один не перечислен.
    3. Как обеспечена сборка и согласованность со следующими задачами цепочки (важно для последующих `Q5FCY` tcell-экрана, `QE882` асинхронной машины и `QG9` chroma-подсветки):
       - Для termbox создан локальный пакет `internal/gomacs/term` (`package term`): точные типы (`Event`, `Key`, `Attribute`, `Modifier`, `InputMode`, `EventType`) и значения констант termbox, потокобезопасное хранение ячеек (`SetCell` с защитой границ от отрицательных/выходящих координат, `Clear`, `CellAt`, `SetSize` 80×24 по умолчанию), курсор и буферизованная очередь событий (`PostEvent`, `PollEvent`, `TryPollEvent`). Существующие вызовы `termbox.*` в редакторе оставлены на месте (импорт с локальным alias `termbox`) — следующая задача `Q5FCY` сможет заменить это на интерфейс экрана с origin+clip-rect поверх `gdamore/tcell/v2`, а `QE882` переписать циклы `PollEvent` в `input.go` как асинхронную машину, не потеряв текущие точки вызова.
       - Для `termbox-util` создан локальный пакет `internal/gomacs/termutil`: `ParseTermboxEvent` портирован один в один из апстрима (сохраняет точные Emacs-строки клавиш `"RET"`, `"C-c"`, `"M-x"`, `"TAB"` и т.п.), `WordCharacter`, `Runewidth`/`RunewidthStr` (через `github.com/mattn/go-runewidth` — уже был в `go.mod`, стал прямой зависимостью), `PrintRune`/`Printstring` и цветные варианты, `YesNo`/`YesNoCancel`/`PressKey`/`ChoiceIndex`, локальный `GetRawChar` и упрощённый пейджер `DisplayScreenMessage` на очереди `term`. Копирайт и `LICENSE` MIT апстрима (`Copyright (c) 2017-2019 chameleon`) сохранены в `internal/gomacs/termutil/LICENSE` и заголовке файла.
       - `highlight` (`zyedidia/highlight`) убран: локальные типы состояния `hlState`/`lineMatch` и лёгкий мост `syntaxHighlighter` (методы `HighlightStates`, `HighlightMatches`, `ReHighlightStates`, `ReHighlightLine` — безопасные no-op мосты до задачи подсветки на chroma `QG9`); `editorSelectSyntaxHighlight` выставляет `MajorMode` по расширению файла (`lisp` для `.lisp/.lsp/.el/.scm/.ss`, `zygomys` для `.zy`, иначе `Unknown` и вызов `ExecHooksForMode` только при активном режиме), `LoadSyntaxDefs` пуст (нет `AssetNames`/`MustAsset`).
       - `configdir`/`go-homedir` убраны: `expandHome` реализован через `os.UserHomeDir()` (поддерживает `~` и `~/...`, `AbsPath` использует расширенный путь). В `MouseYankXsel` (`mouse.go`) вызов удалённого `shellCmd` заменён прямым `exec.Command(prog, args...).Output()` без shell и без `shellquote` — буфер обмена X (`xsel`/`xclip`) продолжает работать.
       - Зависимость `glycerine/zygomys` v5.1.2+incompatible (`github.com/glycerine/zygomys/zygo`, алиас `glisp`) добавлена в `go.mod` штатно через `go get` — `lisp.go` не менялся в части движка Lisp и остаётся на v5.1.2 до отдельной задачи решения `TSK-01MAY4QNMX...` (которая явно ссылается на v5.1.2+incompatible). `go mod tidy` выполнен — diff `go.mod` только добавляет `zygomys` v5 и переводит `mattn/go-runewidth` в прямые зависимости.

    Тесты и проверки:
    - Все исходные тесты снапшота (`region_test.go`, `undo_test.go`, `word_test.go`) проходят без изменений логики.
    - Добавлены новые тесты: `term/term_test.go` (ячейки и защита границ, очистка, курсор, режим ввода, очередь событий — покрытие `term` 94.7%), `termutil/termutil_test.go` (15+ случаев `ParseTermboxEvent`, ширины рун/строк, печать строк/управляющих символов через `CellAt`, `YesNo`/`YesNoCancel`/`PressKey`/`ChoiceIndex`/`GetRawChar`/`DisplayScreenMessage` через заранее поставленные в очередь события — покрытие `termutil` 68.5%), `path_syntax_test.go` (`expandHome`/`AbsPath` и выбор режима подсветки).
    - Полные `go vet ./...`, `go test ./... -count=1` и `go build .` по всему репозиторию — прошли (теперь `./...` снова включает `internal/gomacs` и зелёный).
    - Последовательный `go test -race -p 1 -timeout 20m ./internal/gomacs/... ./internal/logic ./internal/service -count=1` — `RACE OK` (rc=0, 0 DATA RACE).
    - Покрытие `go test -covermode=atomic -coverprofile=coverage.out ./...` + `scripts/check-coverage.sh` — 78.5% (минимум 60%), `rc=0`; `coverage.out` и временный бинарник `./tasking` удалены.
    - `gofmt` выполнен для `internal/gomacs`, `git status` чистый, никаких пользовательских UI/tape/baseline изменений на этом промежуточном шаге ещё нет (редактор ещё не подключён к экранам Tasking).
created_at: 2026-12-28T10:56:39.457020242Z
updated_at: 2026-12-31T02:15:56.976502419Z
completed_at: 2026-12-31T02:15:56.976502419Z
reopened_at: null
deleted_at: null
---

В internal/gomacs переименовать package main → gomacs; удалить dired.go, shell.go, suspend.go, suspend_posix.go, bindata.go, syntax_files и связанный с ними код; устранить зависимости nsf/termbox-go, japanoise/termbox-util, uinta-labs/configdir, mitchellh/go-homedir, kballard/go-shellquote, zyedidia/highlight; добить сборку пакета go build ./internal/gomacs.
