---
schema: 1
id: BUG-01MAVS2KHSRPXNCZET27A0CC1A
kind: bug
title: Флакающий TestMemoryLimitTerminatesAllocationLoop под -race
priority: 100
parent: TSK-01MAVE2SDEZ0ZQDFPDTXJ1Y7N3
result: |-
    Исправлено, коммит 0ca49c5 «Make the memory limit test deterministic under -race».

    Причина подтверждена: TestMemoryLimitTerminatesAllocationLoop оставлял активными дефолтные MaxSteps=1M и CallTimeout=2s, а проверка памяти в runGuard.preCall выполняется только на каждом 4096-м шаге. Под -race медленный цикл аллокаций успевал упереться в CallTimeout раньше, чем рост кучи превысил 1 МиБ, и тест возвращал LimitError.Kind="timeout" вместо "memory".

    Исправление по предложению бага: в тесте отключены конкурирующие лимиты (CallTimeout=0, MaxSteps=0, MaxDepth=0), активен только MaxMemoryBytes=1<<20. Исход детерминирован: цикл ограничен 200000 итераций, а retained cons-ячейки заведомо превышают 1 МиБ до его конца, поэтому при регрессии проверки памяти тест завершится err=nil (fail, без зависания), а не повиснет. В комментарий добавлено обоснование.

    Соседние лимит-тесты проверены на ту же чувствительность и безопасны:
    - TestStepLimitTerminatesInfiniteRecursion и TestDepthLimitTerminatesDeepRecursion требуют ≤1000 шагов — даже под -race это миллисекунды, CallTimeout недостижим;
    - TestCallTimeoutTerminatesEndlessLoop: замер полного цикла 200000 итераций без race дал 1.47s против порога CallTimeout=100ms — запас 14x, риск «цикл закончился раньше таймаута» отсутствует и на быстрых машинах;
    - TestLoadEnforcesStepLimit, TestEngineFailsFastAfterLimitBreach, TestEvalEnforcesLimits, TestLoadWithDiagnosticsAppliesLimits — шаговые лимиты 20–100 шагов, время пренебрежимо.

    Проверки: go test -race -count=10 -run TestMemoryLimitTerminatesAllocationLoop ./internal/logic/ — 10/10 ok (0.6s/прогон); gofmt чист; go test ./..., go test -race ./..., go vet ./..., go build . — чисто; покрытие 84.8% ≥ 60%. Блокировка полного go test -race ./... снята.
created_at: 2026-12-27T12:54:43.001043904Z
updated_at: 2026-12-29T08:03:33.552966833Z
completed_at: 2026-12-29T08:03:33.552966833Z
reopened_at: null
deleted_at: null
---

`go test -race -run TestMemoryLimitTerminatesAllocationLoop ./internal/logic/` падает стабильно на чистом master (проверено без локальных изменений, HEAD 72b3314): LimitError.Kind = "timeout", want "memory". Под race-детектором аллокации замедлены, и 2-секундный CallTimeout успевает сработать раньше, чем рост кучи превысит лимит теста (heap check идёт раз в heapCheckInterval=4096 шагов). Вне race тест проходит. Предложение: в тесте отключать таймаут (Limits.CallTimeout=0) или повышать памятный лимит/шаг проверки так, чтобы исход превышался детерминированно; заодно проверить соседние лимит-тесты на ту же чувствительность. Блокирует полный `go test -race ./...`.
