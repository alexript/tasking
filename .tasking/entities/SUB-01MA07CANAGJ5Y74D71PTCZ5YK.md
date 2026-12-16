---
schema: 1
id: SUB-01MA07CANAGJ5Y74D71PTCZ5YK
kind: subtask
title: Стабилизировать закрытие ACP-соединения
priority: 0
parent: TSK-01MA0799DJSJKA127DX9AGEP1F
created_at: 2026-12-16T20:05:57.546679229Z
updated_at: 2026-12-16T20:54:30.4147999Z
completed_at: 2026-12-16T20:54:30.4147999Z
deleted_at: null
---

При прогоне go test -covermode=atomic -coverprofile=coverage.out ./... тест TestInitializeTimeoutAndHungProcessCleanup однажды завершился ошибкой 'ACP connection remains open' в internal/acpclient/failure_test.go:33. Обычные и race-прогоны прошли, пять повторов теста также прошли, то есть проблема нестабильная. Agent.Close в internal/acpclient/process.go закрывает pipes и ждёт процесс, но не гарантирует завершение Connection.Done перед возвратом.

Сделать закрытие соединения детерминированным и идемпотентным, дождаться завершения протокольного цикла без зависания. Добавить повторяемый тест на hung process и закрытие при ошибке initialize; прогнать стандартные проверки и многократный race-прогон.
