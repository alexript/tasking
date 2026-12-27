---
schema: 1
id: TSK-01MATDQBJKEN3808GQMX945AY0
kind: task
title: Инвентаризация переносимых доменных правил и план итераций
priority: 10
parent: STO-01MAPSTY1DZS229148FSETJDYD
result: |-
    ИНВЕНТАРИЗАЦИЯ ПЕРЕНОСИМЫХ ПРАВИЛ (internal/domain, internal/query).

    Чистые предикаты/правила (переносимы целиком, читают map[ID]*Entity):
    1. Готовность: EntityState (open/ready/blocked/deleted по зависимостям), IsDone/IsDoneForSynchronization (вычисляемое done с memoизацией и защитой от циклов), BlockedDependencies, ActiveChildren — status.go.
    2. Зависимости и циклы: SetDependencies/AddDependencies/RemoveDependencies с проверкой самоссылок и циклов (dependencyPath), Blocks (обратные ссылки) — dependencies.go.
    3. Связи related_to: LinkRelated/UnlinkRelated (каноническая пара на holder'е, идемпотентность), Related (прямые+обратные, сортировка) — relations.go.
    4. Завершение: Complete (ручное завершение листьев, отказ контейнеров с незавершёнными детьми, синхронизация completed_at контейнеров), Reopen (цепочка переоткрытия предков, reopened_at, идемпотентность) — status.go.
    5. Иерархия: ValidateParent/ValidateParentAvailability/ValidateParentForCreation, Move/Rename правила — entity.go.
    6. Кросс-валидация проекта: ValidateEntities (missing parent/dependency/relation, invalid kinds, циклы, duplicate relations) — покрывает storage-валидацию.

    НЕ переносимы / остаются в Go: NewID (энтропия/счётчик ULID), механика мягкого удаления ( timestamps-мутации), регрессионная доменная логика, PickWork-компаратор (горячий путь, детерминированное ранжирование в query — рекомендация: оставить в Go; расширение/переопределение фильтров — отдельная история 2060).

    ПЛАН ИТЕРАЦИЙ (от наименее к критичным):
    - И1 (TSK-01MATDR4YKMR3ZB6258JSEK2TX): правила готовности — lisp-предикаты + хост-примитивы доступа к сущностям (entityGet, entityChildren, entityDependencies, entityDone).
    - И2: правила графа зависимостей (cycle detection, Blocks) + кросс-валидация зависимостей.
    - И3: правила related_to (канонические пары, идемпотентность).
    - И4: правила завершения и переоткрытия (Complete/Reopen с injected clock).
    - И5: валидация иерархии (parent rules, move/rename).

    КРИТЕРИИ ПРИЁМКИ КАЖДОЙ ИТЕРАЦИИ: существующие тесты домена проходят без изменений; parity-тесты Go-результат vs lisp-результат на фикстурах; замер hot-path до/после (EntityState вызывается в циклах индексации — ориентир: <5% деградации на проекте ~700 сущностей; при превышении — кэширование lisp-результатов в индексе). Изменений кода нет; отчёт в result.
created_at: 2026-12-27T00:17:05.619359066Z
updated_at: 2026-12-27T00:19:26.079808188Z
completed_at: 2026-12-27T00:19:26.079808188Z
reopened_at: null
deleted_at: null
---

## Что сделать

Инвентаризация переносимых доменных правил из Go-кода (internal/domain, internal/query): иерархия, зависимости и циклы, готовность и порядок PickWork, правила завершения, валидация. Разбить на итерации от наименее критичным к критичным (начать с правил готовности); зафиксировать список итераций и критерии приёмки каждой.

## Проверки

Исследовательская задача: отчёт с таблицей правил → итераций в result; изменений кода нет.
