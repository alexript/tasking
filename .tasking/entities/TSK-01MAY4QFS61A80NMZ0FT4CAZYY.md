---
schema: 1
id: TSK-01MAY4QFS61A80NMZ0FT4CAZYY
kind: task
title: Сохранение, session, outline, goto-definition
priority: 4000
parent: STO-01MAY4PMKNEXDJ3DJG82014NH7
depends_on:
    - TSK-01MAY4QF7281WPZ730TYEDTZN7
result: 'Выполнено напрямую как атомарное звено ранее декомпозированной цепочки встраивания gomacs (prio 4000). Коммит: fb21b6957129385154f8a3877d0d8bb279315810 (обновление документа плана автокоммитом сервера: f898cbf). 1) Сохранение: Ctrl-S (Save) и Shift-Ctrl-S / Ctrl+Shift+Rune(''S'') (SaveAll) перед записью подтягивают текст из gomacs-мостов через SyncContentFromBuffer (без затирания курсора хоста), затем сохраняют через service.SaveLogicSource с проверкой storage.Version. Внешний конфликт открывает модал logic-external: overwrite (persist с conflict.External) и reload/discard (reloadExternal с синхронизацией gomacs-буфера и baseline) проверены. После SaveAll для каждого записанного буфера вызывается syncSavedGomacsBridge (baseline + dirty сброшены на всех мостах). В BufferBridge добавлены SyncContentFromBuffer и BufferManager.Bridges(). 2) Навигация и курсор: jumpToLine (goto line, outline по Enter, переходы) выставляет view.cursorLine/cursorColumn и gomacs-курсор; ''g'' (goToDefinition) берёт строку и руновую колонку через cursorLineAndRuneColumn и синхронизирует правки gomacs перед поиском символа; список вхождений/поиск (openLogicLocationMode) сбрасывает cursorColumn=0. Байтовая колонка конвертируется в руновую для logicSymbolAt. Виджет Area *tview.TextArea и существующие simulation-тесты сохранены и зелёные (замена виджета — на этапе TP33). 3) Session restore: в state.LogicBufferState добавлено поле CursorColumn (yaml:"cursor_column,omitempty"); rememberSession сохраняет строку и байтовую колонку активного редактора и view фоновых буферов, restoreSession восстанавливает оба значения (loadBuffer позиционирует Area и мост gomacs). 4) Тесты: новый internal/tui/logic_gomacs_cursor_test.go — 3 теста (Save/SaveAll из несинхронизированных правок EditorBuffer, оба варианта Shift-Ctrl-S, конфликт overwrite и reload/discard; goto line, outline Enter+Esc, go-to-definition, прыжок из поиска вхождений; рестарт приложения с восстановлением строки и байтовой колонки в UTF-8/Cyrillic строке у активного и фонового буферов, проверка cursor_column в YAML и state.Load). Проверки: gofmt, go vet ./... (rc=0), полный go test ./... -count=1 (rc=0), go build . (rc=0), go test -race ./internal/state ./internal/gomacs/... (rc=0), go test -race ./internal/tui -run TestLogic (rc=0), полное покрытие 79.3% при пороге 60% (check-coverage.sh rc=0). UI, baselines и tape не менялись.'
created_at: 2026-12-28T10:56:50.470245996Z
updated_at: 2026-12-31T04:29:33.858770184Z
completed_at: 2026-12-31T04:29:33.858770184Z
reopened_at: null
deleted_at: null
---

Поверх новой курсорной модели gomacs работают: Ctrl-S/Shift-Ctrl-S и общий SaveAll, сохранение через service.SaveLogicSource с конфликт-резолюцией storage.Version (внешние изменения, recover/discard), goto line, outline (список defn) с переходом по Enter, goto-definition и список ссылок, session restore (logic_session.go) с восстановлением буферов и позиции курсора после рестарта.
