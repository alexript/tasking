---
schema: 1
id: TSK-01MAY4Q60K371EY825TVG9SWCR
kind: task
title: 'Мышь: перенос на tcell или вырезание'
priority: 4000
parent: STO-01MAY4PK81C7ZPQY8W2V8XM7GF
depends_on:
    - TSK-01MAY4Q5FCYJTQPNVKPEMAHZKN
result: |-
    Выполнено напрямую как атомарное звено ранее декомпозированной цепочки gomacs (prio 4000). Коммит: 895fe5086cfa6a393c47b92ede16b9b276f64837 (решение также внесено в документ плана отдельным автокоммитом сервера).

    РЕШЕНИЕ: вырезать legacy `mouse.go` на первый этап (не переносить на tcell).
    Причины:
    1) Legacy `mouse.go` (`JumpToMousePoint`, `MouseDragRegion`, `MouseScrollUp/Down`, `MouseYankXsel`) оперирует напрямую глобальными `Global.WindowTree` и `Global.CurrentB` и меняет сырые поля `buf.cx`/`buf.cy`/`buf.rowoff` в обход модели курсора `SetCursorPosition` и мостов `BufferBridge`/`BufferHooks` Tasking — такая мышь не синхронизировала бы курсор с `logicBuffer` и рассинхронизировала бы виджет.
    2) Геометрия `winTree.mouseInBuffer` содержит ошибки: проверка `my <= y+wx` сравнивает Y с шириной окна вместо `y+wy`, а строка считается как `my%wy` вместо относительного `my-y`, что ломает клики в нижних/разделённых окнах.
    3) `mouse2` (`mouse-yank-primary`) вызывает внешние `xsel`/`xclip` через `os/exec` — прямой запуск внешних процессов из встроенного редактора, недопустимый в TUI-хосте и расходящийся с ранее принятым в цепочке решением об удалении `shell.go`/внешних зависимостей (плюс риск зависания/недоступности X11 на headless-окружении).
    4) Видимым виджетом редактора логики сейчас является `tview.TextArea` (`editor.Area`), которая уже штатно обрабатывает мышь средствами tview (а клики по вкладкам — существующий `logicTabBar.GetMouseCapture` в `logic.go`, задокументированный в `docs/keyboard-controls.md`). Поэтому вырезание legacy-слоя не убирает никакой работающей сегодня мыши пользователя.

    Что изменено:
    - Удалён `internal/gomacs/mouse.go` целиком (158 строк вместе с `os/exec`, `getXsel`, `mousestate`).
    - В `commands.go` удалены команды `mouse-set-point`, `mouse-drag-region`, `mwheel-scroll-up`, `mwheel-scroll-down`, `mouse-release`, `mouse-yank-primary` и `getMousek` (парсинг `<mouse... X Y>` в `GetCommand`).
    - В `lisp.go` (`LoadDefaultConfig`) удалены биндинги `mouse1`, `mouse2`, `mouse4`, `mouse5`, `up-mouse` и `defmode "xsel-jump-to-cursor-mode"`.
    - В `input.go` удалён `ParseMouseEvent` (и неиспользуемый импорт `fmt`); из `EditorState` и `InitEditor` удалены поля `MouseX`/`MouseY`.
    - В `InputMachine.HandleEvent` события `term.EventMouse` вне промпт-сессии возвращают `false` и НЕ маршрутизируются в `HandleKey` — хост-виджет сам получает и обрабатывает мышь; в промпт-сессиях прежний контракт сохранён (`handleEventKey` игнорирует мышь без изменения буфера ввода).
    - Базовые поля `MouseX`/`MouseY` и константы `term.MouseLeft` и т.п. в `term.Event` оставлены для совместимости структуры события (используются в существующем тесте `input_machine_test.go`).

    Тесты и проверки:
    - Новый `internal/gomacs/input_mouse_test.go`: `TestMouseCommandsAndBindingsRemovedInFirstStage` (после `NewLispInterp(false)` нет ошибок дефолтного конфига, ни одна из 6 мышиных команд не зарегистрирована, ни одного дефолтного биндинга `mouse*` нет) и `TestInputMachineNormalModeLeavesMouseEventsToHost` (мышь в нормальном режиме возвращает false и не вызывает normal key handler, клавиши продолжают доставляться, мышь в минибуфере не меняет ввод и ввод завершается Enter с верным результатом). В `internal/gomacs` не осталось `exec.Command`/`xsel`/`xclip`.
    - Проверки последовательно: `go vet ./...` (rc=0), полный `go test ./... -count=1` (rc=0), `go build .` (rc=0, бинарь удалён), `go test -race ./internal/gomacs/...` (rc=0), покрытие 80.4% при минимуме 60% (`check-coverage.sh` rc=0). Пользовательский UI не менялся: docs/tape/baselines не требуют перезаписи.
created_at: 2026-12-28T10:56:40.467530787Z
updated_at: 2026-12-31T07:08:01.510632318Z
completed_at: 2026-12-31T07:08:01.510632318Z
reopened_at: null
deleted_at: null
---

Решить судьбу мыши: переложить mouse.go на tcell mouse events (EventMouse → координаты региона → gomacs) либо вырезать на первый этап; решение зафиксировать в описании результата задачи.
