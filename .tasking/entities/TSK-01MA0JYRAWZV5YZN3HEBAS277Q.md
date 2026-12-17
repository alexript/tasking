---
schema: 1
id: TSK-01MA0JYRAWZV5YZN3HEBAS277Q
kind: task
title: Устранить небезопасный публичный Connect/Reconnect ACP
priority: 35
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:15.7080108Z
updated_at: 2026-12-17T10:18:35.287960781Z
completed_at: 2026-12-17T10:18:35.287960781Z
deleted_at: null
---

internal/acpclient/session.go:57-84: публичные Manager.Connect/Reconnect запускают агента с голым Handler (MethodNotFound на всё) — без RequestPermission, SecureHandler, терминалов и ограничения рабочего каталога. PLAN 8.2 требует permission dialogs и ограничения корнем проекта. API используется только в session_test.go; TUI идёт через StartSecure. Удалить/задепрекейтить небезопасный вариант или заставить его строить secure-handler по конфигурации; тест на отсутствие доступа к ФС.
