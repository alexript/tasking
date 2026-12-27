---
schema: 1
id: BUG-01MAWEERSD2JRQMKS5WNPGQKF5
kind: bug
title: Race-тест MemoryLimitTerminatesAllocationLoop получает timeout вместо memory
priority: 10
parent: TSK-01MAVE4EHJPKRDFW78R6EJS89A
created_at: 2026-12-27T19:08:21.677887476Z
updated_at: 2026-12-27T19:08:21.677887476Z
completed_at: null
reopened_at: null
deleted_at: null
---

2026-12-27 полный `go test -race ./...` упал в `internal/logic/limits_test.go:79`: `TestMemoryLimitTerminatesAllocationLoop` завершился LimitError.Kind="timeout", ожидался "memory". Обычный `go test ./...` прошёл. Нужно проверить детерминированность срабатывания memory guard под race-detector и устранить причину без отключения проверки лимита. Это блокирует стандартную race-проверку текущей задачи.
