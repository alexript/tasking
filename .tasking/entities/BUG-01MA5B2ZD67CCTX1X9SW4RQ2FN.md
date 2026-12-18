---
schema: 1
id: BUG-01MA5B2ZD67CCTX1X9SW4RQ2FN
kind: bug
title: Неограниченное ожидание блокировки проекта без диагностики
priority: 10
parent: TSK-01MA5B2R9YKYDTAWXT15VVMW2B
created_at: 2026-12-18T19:46:57.574992652Z
updated_at: 2026-12-18T19:46:57.574992652Z
completed_at: null
deleted_at: null
---

`storage.LockProject` ждёт flock через `TryLockContext` до отмены контекста (internal/storage/lock.go:26). При зависании держателя MCP-запрос без клиентского таймаута блокируется неограниченно долго без диагностики; агент видит молчание вместо объяснимой ошибки. Исправление отслеживается задачей TSK-01MA5B2R9YKYDTAWXT15VVMW2B.
