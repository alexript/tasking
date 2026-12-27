---
schema: 1
id: TSK-01MAVE2R2G08NWEGKNXNFAADNE
kind: task
title: Лимиты исполнения lisp в хосте
priority: 10
parent: STO-01MARJ6FFNYNDGMANQS2RSTRZK
result: 'Лимиты исполнения lisp реализованы в internal/logic (коммит 89ab604). Код: структура logic.Limits{CallTimeout 2с, MaxSteps 1e6, MaxDepth 500, MaxMemoryBytes 64МиБ} с DefaultLimits(); NewWithLimits; учёт шагов/глубины через pre/post call-hooks zygomys (шаг = вызов функции, включая Go-примитивы; хвостовые вызовы, свёрнутые в переходы, останавливаются только таймаутом — зафиксировано в плане и тестах); контроль памяти — замер HeapAlloc через каждые 4096 шагов относительно базовой линии оценки. Превышение обрывает оценку паникой с типизированным *logic.LimitError{Kind: steps/depth/memory/timeout}, восстановленным хостом. Таймаут — оценка в goroutine с таймером; интерпретатор нельзя прервать извне, поэтому после любого срабатывания лимита движок tainted: все последующие Load/Eval/Call отказывают до перезагрузки слоёв (Reloader пересобирает новый движок). Load/Eval/Call сериализованы мьютексом движка (zygomys небезопасен для конкурентного использования; гонка FindObject поймана race-тестом и устранена). Конфигурация: ключи logic.limits.{call_timeout_ms,max_steps,max_depth,max_memory_bytes} во встроенных умолчаниях, переопределение по стандартному порядку слоёв, Config.LogicLimits(), валидация неотрицательных целых при Load/LoadIsolated/Save (0 отключает лимит). SourcesOptions.Limits *Limits проброшен в LoadEngine/LoadWithDiagnostics. Тесты: limits_test.go (шаги/глубина/память/таймаут, taint, сериализация конкурентных вызовов, лимиты при загрузке через LoadWithDiagnostics), config/logic_test.go (умолчания, переопределение слоями, 0, отрицательные, нецелые, Save). Документация: раздел «Лимиты исполнения» в плане проекта (раздел 11), docs/configuration.md, docs/development.md. Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build ., coverage 84.2% (мин. 60) — все пройдены.'
created_at: 2026-12-27T09:42:33.296003659Z
updated_at: 2026-12-27T10:17:30.174031115Z
completed_at: 2026-12-27T10:17:30.174031115Z
reopened_at: null
deleted_at: null
---

Лимиты исполнения на стороне хоста: таймаут вызова lisp-функции, ограничение числа шагов и глубины рекурсии, защита от исчерпания памяти. Значения по умолчанию в конфигурации, переопределяются по стандартному порядку слоёв конфигурации. Часть истории STO-01MARJ6FFNYNDGMANQS2RSTRZK.
