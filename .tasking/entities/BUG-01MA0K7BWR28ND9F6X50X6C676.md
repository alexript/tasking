---
schema: 1
id: BUG-01MA0K7BWR28ND9F6X50X6C676
kind: bug
title: Агент молча стартует без MCP-конфигурации при ошибке os.Executable
priority: 30
parent: TSK-01MA0JYR7K3BFF7TGJSHV2FDEY
created_at: 2026-12-16T23:32:57.880616Z
updated_at: 2026-12-17T09:44:17.643686647Z
completed_at: 2026-12-17T09:44:17.643686647Z
deleted_at: null
---

tui/agent.go:124-127: if executable, executableErr := os.Executable(); executableErr == nil { servers = ... } — при ошибке os.Executable() (редко, но возможно: удалённый/перемещённый бинарник, ограничения ОС) агент запускается с пустым списком MCP-серверов без предупреждения. Сценарий PLAN 8.2 «агент выполняет операции через тот же MCP API, включая pick_work» тихо деградирует: агент работает, но не видит задачи.
