---
schema: 1
id: BUG-01MA0K7NZDAJMPPFJJTK8PHKTZ
kind: bug
title: Rename падает Access denied под конкурентной нагрузкой на Windows
priority: 15
parent: TSK-01MA0JZNXD28CZV7ZT1P14M62C
created_at: 2026-12-16T23:33:08.2052745Z
updated_at: 2026-12-17T07:50:11.135399112Z
completed_at: 2026-12-17T07:50:11.135399112Z
deleted_at: null
---

TestMCPAndTUIConcurrentIntegration (mcpserver/integration_test.go:90) в полном прогоне go test ./... упал: rename .tasking-364287436.tmp → TSK-....md: "Access is denied" (30.74s). На Windows MoveFileEx отказывает, если целевой файл открыт другим процессом/handle без FILE_SHARE_DELETE (конкурентные читатели MCP-процесса, TUI-процесса, FileVersion/os.ReadFile в окне записи; вероятен и сканер антивируса). Одиночные прогоны зелёные (mcpserver 63.8s ok у независимого прогона), сбой только под параллельной нагрузкой. Требуется retry с backoff в storage/atomic.go:82 (задача-родитель).
