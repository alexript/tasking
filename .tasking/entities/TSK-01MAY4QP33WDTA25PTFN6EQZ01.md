---
schema: 1
id: TSK-01MAY4QP33WDTA25PTFN6EQZ01
kind: task
title: Тесты и стандартные проверки
priority: 4000
parent: STO-01MAY4PN3GEYZCN7Q87DQ7M2VZ
depends_on:
    - TSK-01MAY4QFS61A80NMZ0FT4CAZYY
    - TSK-01MAY4QG9YG92YDN4Z591YYQH0
    - TSK-01MAY4QNMXZJXVV43QYBPMR1A4
result: |-
    Выполнено напрямую как атомарное звено ранее декомпозированной цепочки gomacs (prio 4000). Коммит: 657fae0c0364d5a9b82298d11f0507eee95ae5d0 (дополнение плана автокоммитом сервера отдельно).

    Обновлены simulation-screen тесты всех восьми сценариев редактора логики — теперь каждый проверяет и модель курсора/мост gomacs, а не только TextArea:
    1) Открытие/закрытие: TestLogicEditorOpensAndSavesPersonalFile (синхронный мост и ActiveKey при открытии), TestLogicEditorCloseConfirmsUnsavedChanges (dirty моста до подтверждения закрытия; после discard список буферов пуст И editor.GomacsManager().Len()==0; при повторном открытии новый мост чистый и совпадает с диском).
    2) Dirty-статус: TestLogicBufferDirtyIndicatorClearsOnSave дополнен проверками br.Dirty(), br.Buffer().Dirty и текста моста до и после Save; также TestLogicEditorOpensAndSavesPersonalFile проверяет переход dirty моста в false после сохранения.
    3) Ctrl-S сохраняет точный текст: TestLogicEditorCtrlSPreservesExactText — текст с trailing spaces и пустой строкой без финального newline совпадает в модели gomacs до нажатия, записывается на диск побайтово и сбрасывает dirty в модели, мосте и EditorBuffer (без временных файлов). Замечание про Save через pullGomacsContentFromBuffer подтверждено и тестами QFS6 (TestLogicGomacsCursorSaveAllAndConflictResolution).
    4) Конфликт внешних изменений: TestLogicEditorExternalChangeChoices (reload external / overwrite external / cancel) проверяет содержимое моста br.Buffer().TextContent() == wantInEditor и согласованность флагов br.Dirty()/Buffer().Dirty с ожидаемым dirty после каждого выбора.
    5) Outline-переходы: TestLogicEditorOutlineJumpMovesCursor проверяет позицию курсора gomacs (CursorPosition == (2,0)), view.cursorLine и Area.GetCursor, последующий Esc закрывает outline и редактор.
    6) Session restore: TestLogicSessionRestoresDirtyBuffersAndCursorAfterRestart проверяет восстановленный мост (TextContent == local, Dirty == true, CursorPosition line == wantRow) и курсор Area после рестарта. Точная байтовая колонка (cursor_column) и UTF-8 проверены дополнительно в TestLogicGomacsCursorSessionRestoreAfterRestart.
    7) Таб-переключение: TestLogicBufferSwitchingKeepsPositions проверяет ActiveKey менеджера gomacs при Tab и Shift-Tab, сохранение курсора фонового моста на строке 4 и его восстановление после возврата вместе с Area.
    8) Длинные имена вкладок: добавлен TestLogicEditorLongTabNamesGomacsBridgesAndSwitching — 4 длинных имени project/*.lisp, рендер 80x24 без полного неукороченного активного имени, совпадение mgr.Keys() с порядком открытых буферов и два полных цикла Tab: позиции курсора (i%2, 1), заданные через gomacs EditorBuffer + SyncFromGomacs, восстанавливаются на каждой вкладке, и ActiveKey/активный буфер совпадают на каждом шаге.

    Исправление в коде: confirmDiscard (internal/tui/logic_editor.go) после s.sources.buffers.drop(s.buffer) вызывает s.sources.reconcileGomacsTabs() — раньше отброшенный буфер удалялся из s.buffers, но его мост оставался в BufferManager gomacs до пересоздания редактора.

    Проверки (все выполнены последовательно с -p 1 на этом хосте): gofmt -l (0 файлов), go vet ./... (rc=0), go test ./... -count=1 (rc=0), go build . (rc=0), ПОЛНЫЙ go test -race -p 1 -timeout 20m ./... -count=1 (rc=0, race по всем пакетам), покрытие. Первый прогон покрытия упал на этапе сборки пакетов ([build failed], «open ~/.cache/go-build/...-d: no such file or directory») из-за внешнего удаления файлов build-кэша Go во время 53-минутного прогона (диск при этом свободен 9.3 ГБ, падений тестов не было). После go clean -cache чистый повторный прогон: go test -p 1 -timeout 20m -covermode=atomic -coverprofile=coverage.out ./... (rc=0), общее покрытие 80.2%, scripts/check-coverage.sh (rc=0, минимум 60%). coverage.out удалён, дерево чистое. Наблюдаемый UI, tape и UX baselines не менялись.
created_at: 2026-12-28T10:56:56.931544367Z
updated_at: 2026-12-31T06:41:17.437747734Z
completed_at: 2026-12-31T06:41:17.437747734Z
reopened_at: null
deleted_at: null
---

Обновить simulation-screen тесты logic_editor (открытие/закрытие, dirty-статус, Ctrl-S сохраняет точный текст, конфликт внешних изменений, outline-переходы, session restore, таб-переключение, длинные имена вкладок) под курсорную модель gomacs; прогнать gofmt, go test ./..., go test -race ./..., go vet ./..., go build . и check-coverage.sh с порогом 60%.
