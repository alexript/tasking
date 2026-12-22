---
schema: 1
id: TSK-01MA4SPYV3VCPXY15W4EW2XX4N
kind: task
title: Query поиска трудоёмких задач
priority: 300
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
result: |-
    Реализован read-only FindComplexTasks (коммит 195435d).

    ## Что сделано
    - internal/query/complexity.go: query.FindComplexTasks + ComplexTasksOptions (ancestor_id, min_score, limit, include_done=false) + EffectiveComplexTasksOptions (defaults: limit 10, min_score 0) + ComplexTaskCandidate {Entity, State, Assessment, Children, BlockedBy}. Deleted исключаются всегда (включая ветку под удалённым родителем через вычисляемое состояние), done — по умолчанию, include_done=true включает их с applicable=false и причиной. Кандидаты — только kind task; учитываются существующие активные subtask/bug children (отсортированы), readiness/blocked состояние и незавершённые зависимости (domain.BlockedDependencies). Сортировка: score desc → priority asc → created_at asc → ID asc; повторный запрос воспроизводим, записи нет.
    - TaskComplexity отрефакторен: тело вынесено в assessTaskComplexity(entities, entity) — FindComplexTasks делает один index.Snapshot() на вызов вместо клона на каждую задачу; TaskComplexity сохраняет прежний контракт и ошибки (nil index, unknown ID).
    - internal/service/complexity.go: обёртка FindComplexTasks под RLock (индекс обновляется мутациями и ApplyExternal — свежесть после локальных и внешних изменений).

    ## Тесты
    - query (complexity_tasks_test.go): ранжирование сложных задач выше простых (score 0), исключение done/deleted и include_done, readiness/blocked, children+blockedBy+context, ancestor-фильтр (включая неизвестный ID), limit/min_score, tie-breakers и стабильность, EffectiveComplexTasksOptions, nil index.
    - service (complexity_tasks_test.go): сквозной вызов, стабильность повторов, limit+min_score; отслеживание мутаций: Complete исключает задачу, include_done возвращает с done-state и applicable=false, Delete исключает даже с include_done; внешние изменения: WriteEntityAtomic+ApplyExternal добавляет внешнюю задачу, Remove+ApplyExternal убирает.
    - Проверки: gofmt, go test ./..., go test -race (query+service), go vet ./..., go build ., coverage 83.7% (check-coverage OK); FindComplexTasks 95.2%, assessTaskComplexity 100%.

    ## Документация
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z: в абзац complexity-v1 добавлено описание query.FindComplexTasks/service.FindComplexTasks (фильтры, исключения, состав кандидата, сортировка, воспроизводимость).
created_at: 2026-12-18T14:43:17.987603692Z
updated_at: 2026-12-22T09:08:37.224211844Z
completed_at: 2026-12-22T09:08:37.224211844Z
reopened_at: null
deleted_at: null
---

Добавить read-only FindComplexTasks с optional ancestor_id, min_score, limit и include_done=false по умолчанию; deleted всегда исключаются из рекомендаций декомпозиции. Учитывать существующих subtask/bug, readiness и блокировки, сортировать по score/priority/created_at/ID с детерминированными tie-breakers. Индекс обновляется после локальных и внешних изменений, повторный запрос воспроизводит результат без записи.
