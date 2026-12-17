---
schema: 1
id: TSK-01MA0K4WGWXCBX2G36581AC9Z9
kind: task
title: Включить покрытие mcpserver в общий coverprofile
priority: 10
parent: STO-01MA0JS53GWEX2ZHKZ7FCWYAJM
created_at: 2026-12-16T23:31:36.6046289Z
updated_at: 2026-12-17T07:20:58.977000069Z
completed_at: 2026-12-17T07:20:58.977000069Z
deleted_at: null
---

PLAN 10: суммарное покрытие 76.3% занижено и не отражает протестированность MCP. Все e2e-тесты internal/mcpserver запускают скомпилированный бинарник как подпроцесс (server_test.go:25-33, resources_test.go:76-84) — реальное покрытие кода сервера не попадает в coverprofile (пакет показывает 0.0% при полном прохождении тестов). Настроить сборку инструментированного бинарника для e2e (coverage-enabled build) или частично перенести тесты на in-memory transport; проверить, что суммарное покрытие стало отражать MCP-код.
