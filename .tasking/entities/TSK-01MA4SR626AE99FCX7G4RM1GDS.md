---
schema: 1
id: TSK-01MA4SR626AE99FCX7G4RM1GDS
kind: task
title: MCP tasking_find_complex_tasks
priority: 300
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
result: |-
    Реализован typed read tool tasking_find_complex_tasks (коммит 72dbca3).

    ## Что сделано
    - internal/mcpserver/complexity_tools.go: FindComplexTasksInput {ancestor_id, min_score, limit, include_done}; FindComplexTasksOutput {algorithm_version=complexity-v1, candidates, defaults {limit, min_score, include_done}}. Кандидат ComplexTaskCandidateView: entity view (только kind task), score, signals (name/value/weight/contribution + text evidence), context, existing active subtask/bug children с id/kind/title/state, blocked_by (незавершённые зависимости), readiness через entity state и suitability: suitable bool + machine-readable suitability_reasons (no_complexity_signals при score 0, already_decomposed при активных детях, blocked при незавершённых зависимостях, done для включённых через include_done). epic/story/subtask/bug не предлагаются — query-слой итерирует только task. Негативные limit/min_score → structured invalid_argument; tool не пишет данные (Reload + FindComplexTasks под RLock).
    - Регистрация в registerReadTools.

    ## Тесты (complexity_tools_test.go)
    - TestFindComplexTasksTool: defaults echo, только task-кандидаты, signals с evidence, suitable=true для сложной задачи, no_complexity_signals для простой (score 0), already_decomposed + children summary для задачи с subtask, blocked + blocked_by, done отсутствует по умолчанию, повторный вызов даёт идентичный порядок (json-сравнение).
    - TestFindComplexTasksToolIncludeDoneAndFilters: include_done возвращает done-задачу с suitability reason done и defaults.IncludeDone=true; min_score/limit/ancestor_id фильтры + применённые defaults; limit=-1 и min_score=1.5 → invalid_argument.
    - TestFindComplexTasksToolDoesNotWrite: количество сущностей и validate не меняются после вызова.
    - Проверки: gofmt, go test ./..., go test -race ./internal/mcpserver, go vet ./..., go build ., coverage 83.8% (check-coverage OK); findComplexTasksTool 90%, complexTaskSuitability 100%.

    ## Документация
    - README.md: tool в списке Read-инструментов + абзац (фильтры, состав кандидата, suitability-причины, гарантии).
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка про tasking_find_complex_tasks.
created_at: 2026-12-18T14:43:58.150285972Z
updated_at: 2026-12-22T09:13:18.639777298Z
completed_at: 2026-12-22T09:13:18.639777298Z
reopened_at: null
deleted_at: null
---

Зарегистрировать typed read tool с фильтрами FindComplexTasks. Output содержит algorithm version, кандидатов только допустимого kind task, score, signals, text evidence, existing children summary, readiness и recommendation suitability; отдельно возвращать применённые defaults. Не предлагать epic/story/subtask/bug для декомпозиции, не менять данные и возвращать структурированные ошибки неверных фильтров.
