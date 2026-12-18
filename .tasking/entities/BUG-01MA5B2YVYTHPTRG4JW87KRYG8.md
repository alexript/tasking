---
schema: 1
id: BUG-01MA5B2YVYTHPTRG4JW87KRYG8
kind: bug
title: MCP-чтения отдают устаревшие данные после чужой записи
priority: 10
parent: TSK-01MA5B2QXNPRWK9ZC8631P35FD
created_at: 2026-12-18T19:46:57.022647261Z
updated_at: 2026-12-18T19:46:57.022647261Z
completed_at: null
deleted_at: null
---

Read-инструменты MCP отдают данные из in-memory индекса, обновляемого только fsnotify-watcher с debounce 100ms (internal/mcpserver/server.go:74, internal/storage/watch.go). Чтение сразу после записи другим процессом возвращает устаревшее состояние или `entity not found`; fsnotify не гарантирует доставку событий. Исправление отслеживается задачей TSK-01MA5B2QXNPRWK9ZC8631P35FD.
