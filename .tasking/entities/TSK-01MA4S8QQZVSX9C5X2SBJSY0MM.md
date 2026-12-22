---
schema: 1
id: TSK-01MA4S8QQZVSX9C5X2SBJSY0MM
kind: task
title: Транзакционный ApplyPriorityChanges
priority: 400
parent: STO-01MA4S6K9AXRB8D1BVTDZP1EWK
result: |-
    Реализован транзакционный service.ApplyPriorityChanges (коммит 59e70b7).

    ## Что сделано
    - internal/service/priority_apply.go: ApplyPriorityChanges(ctx, PriorityChangePlanInput) → ApplyPriorityChangesResult {applied[], no_ops[]}, AppliedPriorityChange {id, previous_priority, priority, version, recommendation_id}. Транзакционность: project lock (lockProject) + reloadForWrite → план нормализуется ЗАНОВО под замком через priorityChangePlanLocked (взаимная исключимость changes/recommendation IDs, unknown/deleted, negative priority, дубликаты, expected_version → version_conflict, совпадение current_priority рекомендации) — любой stale/invalid элемент отклоняет ВСЮ операцию до первой записи. Staging: клон entities, обновляются только priority и updated_at фактически изменённых сущностей (no-op не трогаются). Запись: persistChangedEntities — сортировка по entity ID, per-file optimistic version check, обновление индекса (s.index.Apply) и версий; один ChangeSet "apply_priority_changes" → один git-коммит, watcher получает детерминированный набор событий после commit. Идемпотентность: повторный Apply с теми же данными даёт только no_ops, записей и коммита нет. Ошибка Commit после persist возвращает result + err (как в mutate).
    - Sort: applied и no_ops отсортированы по entity ID.

    ## Тесты (priority_apply_test.go, fixture через createPriorityChangeTask)
    - Appliance: 3 изменения (2 реальных, 1 no-op) → applied=2 отсортированы по ID с previous/new priority и версиями, no-op хранит прежнюю версию (digest не изменился); свежий service.Open подтверждает приоритеты на диске; validate без issues.
    - Идемпотентность: повтор Apply → applied пуст, no_ops=2, версии совпадают с версиями после первого Apply, priority не дрейфует.
    - Stale version: один элемент с нулевым digest → storage.ErrVersionConflict для всей операции; свежий Open: оба приоритета не изменены (нет частичной записи).
    - Recommendation IDs: recommendation из service.PriorityRecommendations (parent_child_mismatch) → applied ровно 1 с suggested priority и recommendation_id; повторный Apply с тем же ID → ErrUnknownPriorityRecommendation (рекомендация исчезла после применения — соответствует зафиксированному в plan-тестах поведению stale рекомендаций).
    - Проверки: gofmt, go test ./..., go test -race ./internal/service, go vet, go build, coverage 83.8% (check-coverage OK).

    ## Документация
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z: в абзац PlanPriorityChanges добавлено описание транзакционного ApplyPriorityChanges (staging под замком, только фактически изменённые, один коммит, идемпотентность, состав результата).
created_at: 2026-12-18T14:35:31.967357988Z
updated_at: 2026-12-22T09:59:28.708049398Z
completed_at: 2026-12-22T09:59:28.708049398Z
reopened_at: null
deleted_at: null
---

Реализовать общий service batch с project lock и expected versions: сначала валидация и staging всех изменений, затем атомарное применение целиком либо откат без частичного diff. Меняются только priority/updated_at фактически изменённых сущностей; повторный Apply идемпотентен, watcher получает детерминированный набор событий после commit.
