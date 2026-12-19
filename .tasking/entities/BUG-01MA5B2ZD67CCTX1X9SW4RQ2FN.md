---
schema: 1
id: BUG-01MA5B2ZD67CCTX1X9SW4RQ2FN
kind: bug
title: Неограниченное ожидание блокировки проекта без диагностики
priority: 10
parent: TSK-01MA5B2R9YKYDTAWXT15VVMW2B
result: 'Исправлено в коммите 640c035: ожидание project flock ограничено lock.project_wait_seconds (default 5s, 0 — до отмены контекста, флаг --project-lock-wait); по истечении возвращается структурированный lock_busy с подсказкой о повторе; отмена контекста вызывающего не маскируется. Покрыто тестами storage/config/service/mcpserver/CLI; race/vet/build/coverage 83.8% проходят.'
created_at: 2026-12-18T19:46:57.574992652Z
updated_at: 2026-12-19T07:12:22.306135954Z
completed_at: 2026-12-19T07:12:22.306135954Z
reopened_at: null
deleted_at: null
---

`storage.LockProject` ждёт flock через `TryLockContext` до отмены контекста (internal/storage/lock.go:26). При зависании держателя MCP-запрос без клиентского таймаута блокируется неограниченно долго без диагностики; агент видит молчание вместо объяснимой ошибки. Исправление отслеживается задачей TSK-01MA5B2R9YKYDTAWXT15VVMW2B.
