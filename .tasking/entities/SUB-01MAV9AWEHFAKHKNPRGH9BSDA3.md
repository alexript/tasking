---
schema: 1
id: SUB-01MAV9AWEHFAKHKNPRGH9BSDA3
kind: subtask
title: 'Итерация 5: валидация иерархии и проекта из lisp'
priority: 40
parent: TSK-01MATDRHG7CCTGDZQB40JK977G
depends_on:
    - SUB-01MAV9AWEHFAKHKNPRGDBM5JNP
result: 'Итерация 5 выполнена (коммит 9f9aef4). Валидация иерархии и кросс-валидация проекта исполняются из lisp. builtin/hierarchy.lisp: parentClassRule(childID, parentID) — зеркало domain.ValidateParent (missing/ok/epic_parent/parent_required/wrong_kind/own_parent; wrong_kind проверяется до own_parent — собственный ID всегда даёт несовпадение вида, own_parent оставлен сторожевым клозом); parentAvailabilityRule — зеркало ValidateParentAvailability (ok/deleted_parent/done_parent; пустой и неизвестный parent у домена доступен); parentForCreationRule — зеркало ValidateParentForCreation (ok/reopen/deleted_parent/done_parent; reopen — subtask/bug под завершённым родителем); moveClassRule — зеркало Entity.Move (форма назначения, без проверки существования/вида цели); renameRule — зеркало Entity.Rename. builtin/validation.lisp: entityIssueCodesRule(id) — ПОЛНЫЙ список кодов storage.ValidateEntities для сущности в порядке валидатора: structural коды (missing/invalid parent, dependency, relation) рекурсией по собственным спискам сущности, duplicate_relation и dependency_cycle через хост-счётчики entityDuplicateRelationCount/entityDependencyCycleCount (графовые обходы, дословные зеркала storage.duplicateRelations и storage.dependencyCycles с прекомпьютом в снапшоте; циклы считаются по стартовым сущностям, дубликаты — по позднему держателю в sorted-ID порядке, включая повтор внутри одного держателя). Хост-примитивы: parentKindFor (таблица validParent), titleBlank, entityDependencyCycleCount, entityDuplicateRelationCount. В base.lisp добавлен generic-помощник logicAppend (zygomys concat отклоняет nil первым аргументом; empty?/first/rest/cons подтверждены пробыми прогонами диалекта). EntityView: ParentClass, ParentAvailability, ParentForCreation, MoveClass, RenameClass, IssueCodes — каждый lisp-hook при наличии (с валидацией классов/кодов) + Go-fallback. Parity: вердикты parent/move/rename сверены точечно с ручными ожиданиями и по дихотомии ok/error с реальными доменными функциями на клонах; IssueCodes сравнивается ПОЛНЫМ списком кодов с storage.ValidateEntities по каждой сущности фикстуры с wrong-kind родителем, отсутствующими/невалидными зависимостями и связями, дубликатом связи внутри держателя, cross-holder дубликатом (TSK-1↔TSK-OPEN) и циклом зависимостей (TSK-CYCLE-A↔B); тесты домена и storage не менялись и проходят. Контракт хоста в плане проекта дополнен примитивами и hook итерации 5. Замер (111 сущности, полный проход, Xeon Gold 6240): parentClass через lisp 3,3 мс (~29 мкс/вызов) против Go 8,6 мкс; issueCodes через lisp 36,4 мс (~328 мкс/вызов) против Go 33,8 мкс — рекурсия по спискам доминирует; путь загрузки storage остаётся на Go-валидации, lisp подходит для явной валидации (doctor) и интерактива, не для индексации при загрузке. Проверки: gofmt, go test ./..., go test -race ./internal/logic/, go vet ./..., go build . — все пройдены. Итоговый отчёт по итерациям 2–5 будет зафиксирован в result родительской задачи TSK-01MATDRHG7CCTGDZQB40JK977G.'
created_at: 2026-12-27T08:19:37.041696661Z
updated_at: 2026-12-27T09:12:26.134738714Z
completed_at: 2026-12-27T09:12:26.134738714Z
reopened_at: null
deleted_at: null
---

Перенос правил валидации иерархии из Go в lisp-исходники по плану инвентаризации (итерация И5): ValidateParent/ValidateParentAvailability/ValidateParentForCreation, правила Move/Rename, кросс-валидация проекта ValidateEntities (missing parent/dependency/relation, invalid kinds, циклы, duplicate relations). Lisp-предикаты + хост-примитивы; поведение и доменные инварианты не меняются — существующие тесты домена проходят без изменений. Parity-тесты Go vs lisp на фикстурах.

Проверки: gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; итоговый отчёт по итерациям 2–5 в result родительской задачи.

<!-- tasking-decompose:fingerprint=5eefa8323407f367cbed2aed96c1d8ff0863977dc44cb6deae777e2216d579d4:index=3 -->
