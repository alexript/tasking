---
schema: 1
id: TSK-01MA0JZNXD28CZV7ZT1P14M62C
kind: task
title: Добавить retry rename при Windows sharing violation
priority: 15
parent: STO-01MA0JRGQVQNH48FJ1YBSAMB46
created_at: 2026-12-16T23:28:45.9979625Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

На Windows os.Rename (atomic.go:82) даёт "Access is denied", если целевой файл в момент rename открыт другим процессом без FILE_SHARE_DELETE. Реальный случай: TestMCPAndTUIConcurrentIntegration (mcpserver/integration_test.go:90) упал в полном прогоне go test ./... при параллельной нагрузке (MCP-процесс + TUI-процесс + параллельные читатели; возможен и сканер антивируса), одиночные прогоны зелёные. PLAN 3.1 требует надёжную атомарную запись при конкурентных процессах. Реализовать ограниченный retry с коротким backoff (например, до 1-2 с, 10-20 попыток) при ERROR_SHARING_VIOLATION/ERROR_ACCESS_DENIED на Windows, сохранив мгновенный отказ для остальных ошибок; добавить тест конкурентной записи/чтения с вторым процессом. Полное доказательство в дочернем баге.
