---
schema: 1
id: TSK-01MAY4QF7281WPZ730TYEDTZN7
kind: task
title: Адаптер буферов и курсора
priority: 4000
parent: STO-01MAY4PMKNEXDJ3DJG82014NH7
depends_on:
    - TSK-01MAY4Q5FCYJTQPNVKPEMAHZKN
    - TSK-01MAY4QEMYVXRBGZRRQVN83AYN
result: |-
    Выполнено коммитом `e282d39` (полный хеш `e282d3996a094a696dbfd4eefec685a7120fad33`).

    Оценка декомпозиции: адаптер хуков, мост одного буфера и менеджер мультибуферности разделяют единый контракт синхронизации и работают как одна единица (поэтому и `QF728` уже была атомарной подзадачей цепочки). Выполнена напрямую без поломки существующего UI и тестов.

    Что сделано:
    1. Модель буфера gomacs без глобального состояния и файлового I/O (`internal/gomacs/buffer_model.go`):
       - `NewTextBuffer(name, content)` и методы `*EditorBuffer`: `SetTextContent`, `TextContent`, `LineCount`, `CursorPosition() (line, byteCol)`, `SetCursorPosition(line, byteCol)`. Текст представлен строками `Rows` (без `\n` в каждой строке), а `strings.Split` / `strings.Join` дают побайтово точный round-trip (`TextContent(SetTextContent(s)) == s` для пустой строки, строк с завершающим `\n`, двойных `\n` и Unicode — проверено тестом), в отличие от `bufio.Scanner`, теряющего завершающий перевод строки.
       - Курсор хранится как `(cy` строка с нуля, `cx` байтовое смещение в строке` — как принято внутри gomacs). `SetCursorPosition` клампит строку в границы существующих строк и подгоняет байтовую колонку вниз до ближайшей UTF-8 границы руны (`utf8.RuneStart`) — никогда не разрезает руну.
       - При построении строк НЕ вызывается `rowUpdateRender` (тот зависит от `Global.Tabsize` и при `Global.Tabsize == 0` делил бы на ноль); `Render`/`RenderSize` заполняются напрямую через `termutil.RunewidthStr`. Файловые функции gomacs (`EditorOpen`/`EditorSave`/`os.*`) в этих методах не вызываются.
    2. Хуковый мост `BufferBridge` и мультибуферный `BufferManager`:
       - `BufferHooks` задаётся хостом: `GetContent`, `SetContent`, `GetCursor`, `SetCursor`, `SetDirty` и опциональный `GetSavedContent` (для точного baseline сохранённого текста — при восстановлении dirty-сессии baseline не приравнивается к отредактированному контенту).
       - `BufferBridge.SyncFromTarget()` (хост → gomacs): берёт текст и позицию курсора из хуков, кладёт в `EditorBuffer` и пересчитывает `dirty` (и `buf.Dirty`) относительно `baseline()`. НЕ вызывает ни одного `Set*`-хука хоста (проверено тестом счётчиками вызовов `setCalls == 0`, `curCalls == 0`) — чистое одностороннее чтение хоста, нет петли обратной связи.
       - `BufferBridge.SyncFromBuffer()` (gomacs → хост): прокидывает `buf.TextContent()` в `SetContent`, курсор `CursorPosition()` в `SetCursor` и итоговый dirty в `SetDirty`. `SetSavedBaseline(saved)` обновляет fallback-baseline и синхронизирует dirty-хук при изменении.
       - `BufferManager`: `OpenBuffer(key, hooks)` (при повторном открытии обновляет только хуки через `SetHooks` и сохраняет сам `EditorBuffer`, его текст и позицию курсора), `Bridge(key)`, `Active()`, `ActiveKey()`, `Activate(key)`, `Keys()`, `Len()`, `ReconcileOrder(keys)`. Каждый `EditorBuffer` владеет собственными `cy`/`cx`, поэтому переключение активного ключа никогда не перезаписывает позиции других буферов. `ReconcileOrder` удаляет отсутствующие ключи и упорядочивает оставшиеся ровно по `keys`, сохраняя указатели `*BufferBridge` и их курсоры (если активный удалён — берёт первый оставшийся или пусто).
    3. Подключение к `LogicEditorScreen` и `logicBuffer` в `internal/tui` (`logic_gomacs_adapter.go` + аккуратные правки в `logic_editor.go`/`logic_buffers.go`/`logic.go`):
       - `logicBufferView` получил `cursorColumn int` (байтовая колонка в строке рядом с `cursorLine`). Раньше запоминалась только строка (и `loadBuffer` не ставил `pendingCursor` для строки 0), поэтому возврат на вкладку терял горизонтальную позицию; теперь `stashBuffer` и `loadBuffer` сохраняют и восстанавливают и строку, и байтовую колонку (с клампом UTF-8), `loadBuffer` ставит `Area.Select` сразу и `pendingCursor` для перерисовки.
       - Хуки `gomacsHooksFor(b)` работают строго над полями `logicBuffer` и виджетом `Area` в памяти:
         - `SetContent` при реальном изменении текста обновляет `b.content`, `history.record`, `b.dirty` и синхронизирует `Area.SetText` под флагом `s.loading` (чтобы не сработал повторно `SetChangedFunc`); при неизменённом тексте — no-op, поэтому синхронизация одного курсора не сбрасывает текст/позицию `Area`.
         - `SetCursor` обновляет `b.view.cursorLine` и `b.view.cursorColumn` и на активном редакторе ставит `Area.Select` + `pendingCursor` с клампом колонки к границе руны.
         - `GetSavedContent` отдаёт `b.savedContent`; `SetDirty` меняет `b.dirty` и вызывает `renderTabs` только при реальном изменении (при реконсиляции табов `SetDirty` не вызывается — рекурсии `renderTabs` нет).
       - Жизненный цикл `LogicEditorScreen` синхронизирован: `Area.SetChangedFunc` пересчитывает байтовую колонку (`currentAreaByteColumn` переводит rune-колонку tview в байтовую колонку строки) и пушит текст/курсор в активный мост gomacs (`SyncFromTarget`); `loadBuffer` реконсилирует набор/порядок/активный ключ менеджера gomacs с таб-баром (`logicBufferKey(layer, name)`), ставит активный ключ текущего буфера и грузит контент/курсор в его `EditorBuffer`; `stashBuffer` синхронизирует покидаемый буфер; `finishSave`, `reloadExternal` и undo/redo (`applyHistoryState`) обновляют контент, baseline и dirty в мосте. `renderTabs` в `logic.go` вызывает `reconcileGomacsTabs`, так что ключи и порядок вкладок менеджера gomacs всегда совпадают с `logicBufferSet.order` и активным буфером.
       - Существующие методы и поле `Area *tview.TextArea` и все ключи/команды сохранения, outline, goto и т.д. не сломаны; дополнительно экспортированы `GomacsManager()`, `GomacsBridge()` и `SyncFromGomacs()` для следующих задач цепочки (`QFS6` сохранение/goto/session поверх курсорной модели и `TP33` тесты). Декомпозиция экрана на новый виджет вместо `Area` в этом задачном звене не требовалась — задача ставит адаптер буферов и курсора через get/set хуки, что выполнено полностью и с проверкой всех существующих simulation-тестов логики.

    Тесты и проверки:
    - Новые unit-тесты `internal/gomacs/buffer_model_test.go` (4 теста): побайтовый round-trip текста (6 вариантов включая пустой и завершающий `\n`), UTF-8 кламп курсора, двусторонний синк `BufferBridge` (0 вызовов хост-сеттеров при `SyncFromTarget`; пуш gomacs→хост обновляет текст/dirty/курсор; `SetSavedBaseline` сбрасывает dirty), `BufferManager` (переключение активного не портит курсоры буферов A/B, `ReconcileOrder` удаляет лишний ключ, выставляет порядок `[c, a]` и сохраняет указатели и курсоры оставшихся мостов).
    - Новый интеграционный тест `internal/tui/logic_gomacs_adapter_test.go` (2 теста, 10 прогонов под `-race` без гонок):
      - `TestLogicGomacsAdapterHooksNoFileIOAndTwoWaySync`: открытие файла → правка в gomacs `EditorBuffer` и `SyncFromGomacs()` обновляет `logicBuffer.content`, `Area.GetText()`, `b.dirty`/`br.Dirty()`/`buf.Dirty` и курсор `(0,12)` через хуки, но ФАЙЛ НА ДИСКЕ при этом не меняется (проверено чтением байтов с диска до `Save`!). Синхронизация одного курсора не меняет текст. `editor.Save()` через существующий сервисный механизм записывает точный новый текст в файл на диске и сбрасывает dirty во всех трёх местах. Затем правка с хоста через `Area.Replace` двусторонне обновляет `logicBuffer.content` и `br.Buffer().TextContent()` и ставит `br.Dirty()`.
      - `TestLogicGomacsAdapterMultiBufferTabsAndCursorPreservation`: три открытые вкладки — ключи и порядок `GomacsManager().Keys()` совпадают с `screen.buffers.order`; курсор `(line=1, byteCol=4)` в первом буфере и `(0, 5)` во втором сохраняются при взаимных переключениях `switchBuffer` и восстанавливаются в `logicBuffer`, `Area` (после draw, `currentAreaByteColumn()==4`) и активном gomacs `EditorBuffer`, а мост второго буфера не перезаписывается; после удаления вкладки (`drop` + `renderTabs`) её мост исчезает из менеджера, а порядок оставшихся ключей снова совпадает.
    - Полные `go vet ./...`, `go test ./... -count=1` (включая все прежние тесты логики, контраста, подсветки Lisp и табов) и `go build .` — прошли (`PHASE1 VET TEST BUILD OK`).
    - Race: `go test -race -p 1 -timeout 20m ./internal/gomacs/...` и отдельно `go test -race -p 1 -timeout 20m ./internal/tui -run 'TestLogic'` — `RACE OK` (0 DATA RACE). Плюс `go test -race -count=10` по новым тестам адаптера — `rc=0`.
    - Покрытие `go test -covermode=atomic -coverprofile=coverage.out ./...` + `scripts/check-coverage.sh` — 79.3% (минимум 60%), `rc=0`. Артефакты покрытия и бинарник `./tasking` удалены. `git status` чистый.
    - Пользовательское поведение экрана логики и наблюдаемый вывод TUI визуально не менялись (существующие simulation-тесты проходят без правок), поэтому UX baselines, GIF и docs не перезаписывались — подсветка через рендер gomacs и полная курсорная модель виджета придут в следующих задачах цепочки (`QG9`, `QFS6`, `QPFN`).
created_at: 2026-12-28T10:56:49.890000719Z
updated_at: 2026-12-31T03:50:15.595314288Z
completed_at: 2026-12-31T03:50:15.595314288Z
reopened_at: null
deleted_at: null
---

Адаптер LogicEditorScreen↔gomacs: содержимое logicBuffer отдаётся в буфер gomacs через get/set hooks (без файлового I/O), dirty-состояние и позиция курсора двусторонне синхронизируются, таб-бар и мультибуферность gomacs согласованы с буферами tasking (переключение вкладок сохраняет курсор каждого буфера).
