---
schema: 1
id: BUG-01MA5B2Z2A68FX9TA5XG3NHFSD
kind: bug
title: expected_version недоступен MCP-клиентам
priority: 10
parent: TSK-01MA5B2R4KDWTEARMV9224STJW
created_at: 2026-12-18T19:46:57.226923269Z
updated_at: 2026-12-18T19:46:57.226923269Z
completed_at: null
deleted_at: null
---

`tasking_update` принимает `expected_version` (internal/mcpserver/write_tools.go:27), но EntityView (internal/mcpserver/resources.go:16), ресурсы и результаты мутаций не возвращают digest файла, инструмента для получения версии нет. Optimistic locking недоступен агентам: все обновления идут last-write-wins, чужие правки перезаписываются молча. Исправление отслеживается задачей TSK-01MA5B2R4KDWTEARMV9224STJW.
