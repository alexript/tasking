---
schema: 1
id: TSK-01MA0JYR4H81T34NR8A1W97V0Z
kind: task
title: Типизировать структурированные ошибки MCP
priority: 30
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:15.5058386Z
updated_at: 2026-12-17T09:05:46.648361024Z
completed_at: 2026-12-17T09:05:46.648361024Z
deleted_at: null
---

PLAN 7.3: структурированные ошибки (код, сообщение, ID, список правил). internal/mcpserver/errors.go:62-64 классифицирует invalid_parent по strings.Contains(err.Error(), "requires parent"), EntityID извлекается regex из текста (errors.go:71-75), Violations всегда один элемент (errors.go:67). Переформулировка текста ошибки в домене молча меняет код для агентов. Рекомендуется: типизированные ошибки-маркеры в domain/service (errors.Is/As), точный ID без regex, полный список нарушенных правил; e2e-тесты стабильности кодов.
