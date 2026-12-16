---
schema: 1
id: SUB-01MA07CAMYJHCTQZD30DKRP45S
kind: subtask
title: Завершать ACP-терминалы при отмене и закрытии сессии
priority: 0
parent: TSK-01MA0799DJSJKA127DX9AGEP1F
created_at: 2026-12-16T20:05:57.534427094Z
updated_at: 2026-12-16T20:47:54.2895636Z
completed_at: 2026-12-16T20:47:54.2895636Z
deleted_at: null
---

SecureHandler.CreateTerminal в internal/acpclient/security.go заменяет контекст запроса на context.Background, а Agent.Close не завершает терминалы из SecureHandler.terminals. Поэтому дочерний процесс терминала может пережить отмену prompt и закрытие агентской сессии, что нарушает PLAN.md 8.2.

Связать терминалы с жизненным циклом prompt/session, при отмене и Close отменять все активные команды, дожидаться их завершения и очищать map. Добавить end-to-end тест с длительным дочерним процессом, проверяющий завершение после cancel и после Close, включая отсутствие goroutine/process leaks.
