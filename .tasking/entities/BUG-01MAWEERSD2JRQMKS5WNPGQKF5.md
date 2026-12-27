---
schema: 1
id: BUG-01MAWEERSD2JRQMKS5WNPGQKF5
kind: bug
title: Race-тест MemoryLimitTerminatesAllocationLoop получает timeout вместо memory
priority: 10
parent: TSK-01MAVE4EHJPKRDFW78R6EJS89A
result: 'Изолированный запуск подтвердил гонку тестовых лимитов: allocation loop под race-detector иногда не успевал накопить 4 MiB до общего CallTimeout 2 s и получал timeout вместо memory. В коммите 7aba700 порог MaxMemoryBytes в TestMemoryLimitTerminatesAllocationLoop уменьшен до 1 MiB; allocation loop и остальные проверки сохранены, поэтому memory guard срабатывает до таймаута. Тест пять раз подряд прошёл с -race в отдельных процессах, итоговый go test -race ./... зелёный.'
created_at: 2026-12-27T19:08:21.677887476Z
updated_at: 2026-12-27T19:11:06.005676386Z
completed_at: 2026-12-27T19:11:06.005676386Z
reopened_at: null
deleted_at: null
---

2026-12-27 полный `go test -race ./...` упал в `internal/logic/limits_test.go:79`: `TestMemoryLimitTerminatesAllocationLoop` завершился LimitError.Kind="timeout", ожидался "memory". Обычный `go test ./...` прошёл. Нужно проверить детерминированность срабатывания memory guard под race-detector и устранить причину без отключения проверки лимита. Это блокирует стандартную race-проверку текущей задачи.
