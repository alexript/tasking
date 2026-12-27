---
schema: 1
id: BUG-01MAVS2KHSRPXNCZET27A0CC1A
kind: bug
title: Флакающий TestMemoryLimitTerminatesAllocationLoop под -race
priority: 100
parent: TSK-01MAVE2SDEZ0ZQDFPDTXJ1Y7N3
created_at: 2026-12-27T12:54:43.001043904Z
updated_at: 2026-12-27T12:54:43.001043904Z
completed_at: null
reopened_at: null
deleted_at: null
---

`go test -race -run TestMemoryLimitTerminatesAllocationLoop ./internal/logic/` падает стабильно на чистом master (проверено без локальных изменений, HEAD 72b3314): LimitError.Kind = "timeout", want "memory". Под race-детектором аллокации замедлены, и 2-секундный CallTimeout успевает сработать раньше, чем рост кучи превысит лимит теста (heap check идёт раз в heapCheckInterval=4096 шагов). Вне race тест проходит. Предложение: в тесте отключать таймаут (Limits.CallTimeout=0) или повышать памятный лимит/шаг проверки так, чтобы исход превышался детерминированно; заодно проверить соседние лимит-тесты на ту же чувствительность. Блокирует полный `go test -race ./...`.
