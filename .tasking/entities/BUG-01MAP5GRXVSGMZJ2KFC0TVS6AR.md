---
schema: 1
id: BUG-01MAP5GRXVSGMZJ2KFC0TVS6AR
kind: bug
title: Флаки TestTerminalExitDoesNotWaitForGrandchild под полным race-прогоном
priority: 30
parent: TSK-01MAP5GD9AQYP7NE89X6SZNQBH
result: 'Причина флака: таймаут ожидания WaitForTerminalExitResponse был 2s, а под полным параллельным race-прогоном запуск тестового бинарника-помощника (race-сборка) превышает этот запас — тест падал с context deadline exceeded, хотя поведение корректное. Тест проверяет, что ожидание не блокируется на grandchild (sleep 10s): регрессия ждала бы полные 10s, корректная реализация возвращается сразу после выхода прямого ребёнка. Таймаут увеличен до 8s — ниже 10s grandchild (различимость регрессии сохранена), с 4x запасом к наблюдавшемуся 2.05s падению. Проверки: gofmt, go vet, go test -race -run TestTerminalExitDoesNotWaitForGrandchild -count=3 — ок; полный go test ./... — exit=0. Коммит 7b2859e.'
created_at: 2026-12-25T08:36:43.579302312Z
updated_at: 2026-12-25T09:56:08.337463574Z
completed_at: 2026-12-25T09:56:08.337463574Z
reopened_at: null
deleted_at: null
---

## Проблема

Тест TestTerminalExitDoesNotWaitForGrandchild (internal/acp, security_test.go:153) падает при полном прогоне go test -race ./... с ошибкой:

--- FAIL: TestTerminalExitDoesNotWaitForGrandchild (2.05s)
security_test.go:153: exit = acp.WaitForTerminalExitResponse{Meta:acp.Meta(nil), ExitCode:(*int64)(nil), Signal:(*string)(nil)}, error = context deadline exceeded

## Что было attempted

1. Полный прогон go test -race ./... (2026-12-25) — тест упал с context deadline exceeded на ожидании WaitForTerminalExitResponse.
2. Изолированный прогон go test -race -run TestTerminalExitDoesNotWaitForGrandchild -count=3 ./... — проходит 3/3.

## Влияние

Тест зависит от таймингов под параллельной нагрузкой других пакетов: ложные падения маскируют реальные регрессии и делают обязательный race-прогон ненадёжным сигналом.

## Направление исправления

Проверить таймаут ожидания exit response в тесте/харнессе: увеличить запас, заменить sleep-зависимую синхронизацию на каналы/состояния, убедиться, что grandchild-процесс корректно завершается под race-сборкой.
