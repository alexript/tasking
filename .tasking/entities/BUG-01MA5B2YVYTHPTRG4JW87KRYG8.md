---
schema: 1
id: BUG-01MA5B2YVYTHPTRG4JW87KRYG8
kind: bug
title: MCP-чтения отдают устаревшие данные после чужой записи
priority: 10
parent: TSK-01MA5B2QXNPRWK9ZC8631P35FD
result: 'MCP `tasking_get`, `tasking_tree`, `tasking_search`, `tasking_ready`, `tasking_pick_work`, document list/get и `tasking://...` resources теперь выполняют `Service.Reload()` с диска перед чтением. Это устраняет зависимость read-after-write от fsnotify и его 100ms debounce; `validate` продолжает использовать собственную перезагрузку. PLAN обновлён согласованным read semantics. Добавлен `TestStdioReadAfterWriteAcrossProcesses` с двумя реальными MCP stdio-процессами: writer создаёт/изменяет сущности, reader немедленно без sleep проверяет get, update, entity resource, search, tree, ready и pick_work. До исправления тест воспроизводил `entity not found` на первом get; после исправления проходит. Коммит `9161d4c` (`fix: refresh MCP reads from disk`). Полные `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .` прошли.'
created_at: 2026-12-18T19:46:57.022647261Z
updated_at: 2026-12-18T23:31:30.69314792Z
completed_at: 2026-12-18T23:31:30.69314792Z
reopened_at: null
deleted_at: null
---

Read-инструменты MCP отдают данные из in-memory индекса, обновляемого только fsnotify-watcher с debounce 100ms (internal/mcpserver/server.go:74, internal/storage/watch.go). Чтение сразу после записи другим процессом возвращает устаревшее состояние или `entity not found`; fsnotify не гарантирует доставку событий. Исправление отслеживается задачей TSK-01MA5B2QXNPRWK9ZC8631P35FD.
