---
schema: 1
id: TSK-01MATDRHG7CCTGDZQB40JK977G
kind: task
title: 'Итерации 2+: зависимости/циклы, завершение, иерархия, валидация'
priority: 40
parent: STO-01MAPSTY1DZS229148FSETJDYD
depends_on:
    - TSK-01MATDR4YKMR3ZB6258JSEK2TX
result: |-
    ИТОГОВЫЙ ОТЧЁТ ПО ИТЕРАЦИЯМ 2–5 (перенос доменных правил на lisp, инвентаризация TSK-01MATDQBJKEN3808GQMX945AY0). Декомпозиция на 4 подзадачи: SUB-01MAV9AWEHFAKHKNPRGC987ZX4 (И2, коммит 75ea4b2), SUB-01MAV9AWEHFAKHKNPRGCM778ZK (И3, коммит f81dbee), SUB-01MAV9AWEHFAKHKNPRGDBM5JNP (И4, коммит 90a1a7b), SUB-01MAV9AWEHFAKHKNPRGH9BSDA3 (И5, коммит 9f9aef4).

    И2 (граф зависимостей): builtin/dependencies.lisp — dependencyClassRule(id, dependencyID) с вердиктами invalid_type/self/missing/cycle/hidden/ok; примитивы entityBlocks, entityDependsPath, kindCanHaveDependencies.
    И3 (related_to): builtin/relations.lisp — relationClassRule (missing/self/invalid_type/deleted/already_linked/ok, удалённость по маркеру DeletedAt) и relationHolderRule (канонический держатель — минимальный ID); примитивы entityRelatedTo, entityRelated, entityRelationPresent, kindCanHaveRelations; HostEntity.RelatedTo.
    И4 (завершение/переоткрытие): builtin/completion.lisp — completionClassRule (missing/hidden/container/blocked/result_required/already_done/ok) и reopenRule (цепочка переоткрытия либо пустой список; скрытые сущности читаются как deleted, а не done); примитивы entityResultEmpty, entityReopenChain; мутации timestamps остаются в Go.
    И5 (иерархия и кросс-валидация): builtin/hierarchy.lisp — parentClassRule, parentAvailabilityRule, parentForCreationRule, moveClassRule, renameRule; builtin/validation.lisp — entityIssueCodesRule(id): ПОЛНЫЙ список кодов storage.ValidateEntities для сущности (включая duplicate_relation и dependency_cycle через хост-счётчики графовых обходов); примитивы parentKindFor, titleBlank, entityDependencyCycleCount, entityDuplicateRelationCount; в base.lisp — logicAppend (concat диалекта отклоняет nil первым аргументом).

    АРХИТЕКТУРА (единая для всех итераций): графовые алгоритмы — прекомпьют в Go-снапшоте (hostSnapshot) или примитивы, зеркалящие доменные функции дословно; lisp-правила фиксируют только порядок композиции и доступны для переопределения слоями personal/project; EntityView-методы (Readiness, DependencyClass, RelationClass, CompletionClass, ReopenChain, ParentClass, ParentAvailability, ParentForCreation, MoveClass, RenameClass, IssueCodes) вызывают hook через Engine.HasFunction и падают назад на встроенное Go-правило — поведение не зависит от наличия переопределения. Контракт хоста в плане проекта (DOC-01MAC8TJ9VF5KXW9BJE899823Z) дополнен всеми примитивами и hook'ами итераций 2–5.

    PARITY: каждая итерация сверяет lisp и Go-fallback с реальным поведением домена/storage — через ошибки домена на клонах (errors.Is), флаги (created/reopened), или полные списки кодов storage.ValidateEntities; фикстуры покрывают все ветви, включая краевые случаи (существующая циклическая зависимость, invalid-связь на эпике, hidden-но-не-deleted endpoint, reopened-контейнер, no-op Reopen на удалённой сущности). Тесты домена и storage НЕ менялись и проходят.

    ЗАМЕРЫ (111 сущности, полный проход, Xeon Gold 6240; lisp против Go): readiness ~9,8 vs ~3,3 мкс/сущность (И1, этап ранее); entityBlocks 0,6 vs 2,0 мкс/сущность; dependencyClass ~21,7 vs ~0,066 мкс; entityRelated 0,34 vs 1,8 мкс/сущность; relationClass ~19 vs ~0,13 мкс; completionClass ~35 vs ~0,094 мкс; reopenChain ~4,4 vs ~0,26 мкс; parentClass ~29 vs ~0,078 мкс; issueCodes ~328 vs ~0,3 мкс. ВЫВОД: оверхед вызова интерпретатора (единичные микросекунды–десятки микросекунд на вызов) приемлем для интерактивной оценки, write-path-валидации и явной валидации (doctor); рекурсивные правила (issueCodes ~328 мкс/сущность) не подходят для полного прохода при загрузке (~70 мс на проекте 700 сущностей). Ни один горячий путь проекта на lisp не переключался — Go-реализации остаются единственными исполнителями в service/storage; lisp-слой — parity-проверенная замена, готовая к поэтапному включению (кэширование результатов в индексе по рекомендации И1). Проверки на каждой итерации: gofmt, go test ./..., go test -race ./internal/logic/ (итогово вся ./... проходит), go vet ./..., go build . — все зелёные.
created_at: 2026-12-27T00:17:44.455906678Z
updated_at: 2026-12-27T09:13:08.430460763Z
completed_at: 2026-12-27T09:12:26.134818715Z
reopened_at: null
deleted_at: null
---

## Что сделать

Последующие итерации переноса доменных правил на lisp по списку из инвентаризации (TSK-01MATDQBJKEN3808GQMX945AY0): зависимости и циклы, правила завершения, иерархия, валидация — от менее критичных к критичным. Каждая итерация: lisp-исходники + хост-примитивы, тесты домена без изменений, замер производительности.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; итоговый отчёт по итерациям в result.
