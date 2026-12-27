---
schema: 1
id: BUG-01MAWCHAJ177VHAQ5S0D4M3TN9
kind: bug
title: Race-тест ReloadLogicBoundedByExecutionLimits сохраняет tainted engine после исправления источника
priority: 10
parent: TSK-01MAVE2T6FWB72XRP9WB8BHPRQ
result: 'Причина подтверждена изолированным воспроизведением: тестовый лимит 50 ms был слишком мал для повторной загрузки всех слоёв под race-detector, а оставшийся после первого таймаута бесконечный цикл продолжает потреблять CPU; повторный таймаут мог снова испортить журнал после исправления spin.lisp. В коммите d89f5e9 лимит оценки увеличен до 500 ms, а верхняя граница полной перезагрузки учитывает layer-loading overhead и составляет 5 s. Тест пять раз подряд прошёл с -race в отдельных процессах; итоговый go test -race ./... зелёный.'
created_at: 2026-12-27T18:34:48.257892298Z
updated_at: 2026-12-27T18:40:22.461048597Z
completed_at: 2026-12-27T18:40:22.461048597Z
reopened_at: null
deleted_at: null
---

2026-12-27 при полном `go test -race ./...` существующий тест `TestReloadLogicBoundedByExecutionLimits` (internal/service/logic_diagnostics_test.go:376) упал: после исправления spin.lisp и повторной перезагрузки запись `{Severity:error Category:load Layer:project File:spin.lisp Message:logic: engine is exhausted after an execution limit breach; reload the logic layers}` осталась в журнале. Обычный `go test ./...` прошёл. Это блокирует стандартную race-проверку задачи экрана диагностики. Нужно изолированно воспроизвести, определить гонку перезагрузки/таймаута или нестабильный тест и устранить причину.
