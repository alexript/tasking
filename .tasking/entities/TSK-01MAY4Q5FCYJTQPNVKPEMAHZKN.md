---
schema: 1
id: TSK-01MAY4Q5FCYJTQPNVKPEMAHZKN
kind: task
title: Интерфейс экрана + реализация на tcell
priority: 4000
parent: STO-01MAY4PK81C7ZPQY8W2V8XM7GF
depends_on:
    - TSK-01MAY4Q511M23YNDD593WQP7E8
result: |-
    Выполнено коммитом `cb3c6df` (полный хеш `cb3c6df564f8073bc719aba6a5351ee1adf73c33`).

    Оценка декомпозиции: задача уже является одним звеном цепочки (разблокирует адаптер буферов и мышь); её результат — интерфейс экрана и его реализация на tcell, тесно связанные в одну смену точек вывода. Выполнена напрямую как атомарный шаг цепочки.

    Что сделано:
    1. Интерфейс экрана (`internal/gomacs`):
       - Тип `Screen` (алиас `term.Screen`) в `internal/gomacs/screen.go`: методы `Size() (int, int)`, `SetCell(x, y int, ch rune, fg, bg Attribute)`, `Clear(fg, bg Attribute)`, `Flush()`, `SetCursor(x, y int)`, `HideCursor()` (добавлены курсорные методы, необходимые редактору, чтобы курсор тоже шёл в координатах виджета, а не всего экрана).
       - Управление активным экраном: `SetScreen(s Screen)` / `CurrentScreen() Screen` (`nil` возвращает общий дефолтный `MemoryScreen` 80×24). `SetScreen` синхронизирует активный экран и с `termutil` (`termutil.SetScreen`), поэтому ВСЕ пути вывода идут через интерфейс экрана.
       - В `internal/gomacs/term` добавлен `MemoryScreen` (`NewMemoryScreen`) для дефолтного/тестового состояния до прикрепления tcell-экрана; глобальные функции вывода ячеек удалены, `term` оставлен для типов/констант событий и очереди событий (до перехода ввода на асинхронную машину в следующих задачах).
    2. Замена прямых вызовов на интерфейс экрана:
       - Все вызовы отрисовки в `input.go`, `main.go`, `mouse.go`, `render.go`, `syntax.go`, `window.go` заменены: `termbox.SetCell/Clear/SetCursor/HideCursor/Flush/Size` → `CurrentScreen().SetCell/Clear/SetCursor/HideCursor/Flush/Size`. Оставшиеся ссылки на `termbox` (типы `Event`/`Attribute` и константы событий/мыши) переведены на локальный пакет `term` — в `.go`-файлах редактора не осталось ни одного идентификатора `termbox` (проверено `grep`).
       - В `internal/gomacs/termutil` все операции вывода и очистки (`PrintRune`, `Printstring`, `ClearLine`, пейджер `DisplayScreenMessage` и строки промптов) переведены с глобального состояния `term` на `Screen()` — текущий экран интерфейса `term.Screen` (`SetScreen`/`Screen`). Таким образом даже существующие сигнатуры `termutil.*` пишут в регион активного экрана, а не в глобальный экран.
    3. Реализация на `gdamore/tcell/v2` (`TCellScreen`):
       - Конструктор `NewTCellScreen(target tcell.Screen, originX, originY, width, height int)` работает с любым `tcell.Screen` (реальным экраном tview через `Application.Screen()` или `tcell.NewSimulationScreen`); при `width`/`height <= 0` берётся оставшийся размер целевого экрана от origin.
       - Логический `Size()` возвращает размер ВИДЖЕТА (`width, height`), а не размер всего терминала `target.Size()`, поэтому существующая координатная логика редактора работает в координатах региона (0..width-1, 0..height-1).
       - `origin` и clip-rect: каждая ячейка записывается по физическим координатам `originX+x, originY+y` ТОЛЬКО если `0 <= x < width && 0 <= y < height` И точка внутри clip-rect (`SetClipRect(x, y, width, height)` в логических координатах виджета). Вне clip-rect `SetCell` игнорируется.
       - `Clear` очищает только пересечение виджета и clip-rect через цикл `SetContent(' ')` — общий `target.Clear()` всего экрана НЕ вызывается.
       - `Flush` вызывает `target.Show()`; `SetCursor` транслирует `(originX+x, originY+y)` только для точки внутри clip-rect, иначе вызывает `HideCursor()`; `HideCursor` скрывает курсор. Также добавлены методы `Resize(w, h)` (обновляет размер региона и сбрасывает clip на полный регион) и `SetOrigin(x, y)` для обновления из layout tview.
       - Стили `term.Attribute` маппятся в `tcell.Style` (`tcellStyle`/`tcellColor`): индексы 16-цветной палитры в `tcell.Color*`/точные hex для оттенков, `AttrReverse` → `.Reverse(true)`, `AttrBold` → `.Bold(true)`; ширина рун и отрисовка по-прежнему используют `go-runewidth` (уже в `go.mod`).
    4. Зависимости: `nsf/termbox-go` и `japanoise/termbox-util` отсутствуют как в `go.mod`/`go.sum` (проверено `grep` — вывод `no termbox modules in go.mod/go.sum`), так и в импортах кода (мосты локальные, внешние модули ни разу не добавлялись в корневой модуль).

    Тесты и проверки:
    - `term/term_test.go` обновлён под `MemoryScreen`; `termutil/termutil_test.go` проверяет маршрутизацию отрисовки через явный `MemoryScreen` (`SetScreen`).
    - Новый `internal/gomacs/screen_test.go` (`TestTCellScreenOriginClipAndWidgetBounds`) на `tcell.NewSimulationScreen("UTF-8")` размером 40×20: виджет 12×6 с origin (5,3), предзаполненный «чужой» маркер `'Z'` в (1,1). Проверяются `Size()==12x6`, точки углов региона, отклонение точек вне региона, маршрутизация `termutil.Printstring` и `EditorRow.Print` через активный экран, и ПОСКАННЫЙ перебор всех 40×20 ячеек `GetContent`: все непробельные клетки существуют ровно в ожидаемых 10 позициях внутри региона плюс маркер вне региона (ни одной посторонней записи!). Затем проверяются маппинг курсора через origin (`GetCursor` → (7,4,visible)), установка `SetClipRect(1,1,5,3)` (игнор записи вне clip, скрытие курсора вне clip, `Clear` только внутри clip и не трогает ни `'A'` вне clip, ни `'Z'` вне виджета), а также `Resize` и `SetOrigin`.
    - Полные `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `go build .` — прошли (`BUILD VET TEST OK`).
    - `go test -race -p 1 -timeout 20m ./internal/gomacs/... -count=1` — `RACE OK`.
    - Покрытие `go test -covermode=atomic -coverprofile=coverage.out ./...` + `scripts/check-coverage.sh` — 78.5% (минимум 60%), `rc=0`. Покрытие локальных пакетов: `term` 81.0%, `termutil` 69.8%. `coverage.out` удалён, `git status` чистый.
    - Пользовательский UI Tasking пока не затронут (пакет ещё не подключён к `LogicEditorScreen` — адаптер будет в задачах `QF728...` и последующих), поэтому docs/GIF/baselines этим коммитом не меняются.
created_at: 2026-12-28T10:56:39.916219233Z
updated_at: 2026-12-31T02:32:09.745460423Z
completed_at: 2026-12-31T02:32:09.745460423Z
reopened_at: null
deleted_at: null
---

Ввести в internal/gomacs интерфейс экрана (размер, SetCell, Clear/Flush-эквиваленты) вместо прямых termbox-вызовов; реализовать поверх gdamore/tcell/v2 с origin+clip-rect, чтобы весь вывод ложился в регион виджета внутри tview (не во весь экран); убрать nsf/termbox-go и japanoise/termbox-util из go.mod; go-runewidth уже есть в проекте.
