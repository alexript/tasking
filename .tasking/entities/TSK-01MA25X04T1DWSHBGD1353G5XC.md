---
schema: 1
id: TSK-01MA25X04T1DWSHBGD1353G5XC
kind: task
title: Проверить UX-сеанс реальным MCP-клиентом
priority: 44
parent: STO-01MA25S30WEV6RA5Z3PK6ZQRQS
created_at: 2026-12-17T14:18:35.546765481Z
updated_at: 2026-12-18T09:06:20.954594641Z
completed_at: 2026-12-18T09:06:20.954594641Z
deleted_at: null
---

Добавить MCP end-to-end тест через stdio: initialize, tools/list, tasking_ux_start, последовательность tasking_ux_action, tasking_ux_observe и tasking_ux_finish.

Проверить реальное создание сущности во временном проекте, наличие отчёта, структурированные ошибки и неизменность исходного проекта. Добавить сценарии отмены контекста и завершения MCP-сервера с активным сеансом.

## Критерии готовности
- Полный цикл выполняется реальным protocol client, а не прямыми вызовами tool handlers.
- После теста нет активных горутин и временных процессов.
- Тест проходит в общем go test ./... и под race detector.
