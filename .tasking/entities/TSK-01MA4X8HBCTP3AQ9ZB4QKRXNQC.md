---
schema: 1
id: TSK-01MA4X8HBCTP3AQ9ZB4QKRXNQC
kind: task
title: Многопроектность и синхронизация user state
priority: 700
parent: STO-01MA4X5B63QK4KQBAJE6BA3YE2
result: |-
    Многопроектность и синхронизация user state проверены тестами (коммит f2a904f, internal/service/groups_multi_test.go).

    ## Покрытие
    - Одна группа, определённая в проекте A, видна в проекте B (общий XDG store), при этом memberships изолированы: каждый проект пишет в свой файл по project hash, листинг каждого проекта содержит только его связи.
    - Переименование группы в A видно в обоих проектах при следующем чтении.
    - Reload после внешнего изменения XDG state: прямая запись в store видна обоим service-экземплярам без кэша (UserGroups читает с диска под user lock).
    - Restart: новый service.Open того же проекта видит группы и memberships без потерь.
    - Удалённый epic: membership сохраняется в истории (DeletedAt == nil), UnassignEpic удалённого epic даёт ErrEpicDeleted (без молчаливой правки).
    - Конкурентные MoveEpic из двух writer'ов сериализуются user lock + expected version: ровно одна активная связь, все операции успешны.
    - Отсутствие записей в project Git: service с FakeCommitter — полный набор group-операций (create/rename/assign/move/unassign/delete/restore) не порождает ни одного CommitRequest сверх уже сделанных операциями над сущностями.

    ## Вывод
    Код service/state уже обеспечивал требуемые свойства; задача зафиксирована регрессионными тестами. go test ./..., vet, build, gofmt — чисто.
created_at: 2026-12-18T15:45:19.724124856Z
updated_at: 2026-12-21T11:46:14.74972249Z
completed_at: 2026-12-21T11:46:14.74972249Z
reopened_at: null
deleted_at: null
---

Обеспечить независимые memberships одной группы в разных проектах, reload после внешнего изменения XDG state и согласованную сериализацию нескольких TUI-процессов через user lock/expected version. Проверить restart, удалённый project/entity, переименование группы во всех проектах и отсутствие записей в project Git или auto-commit ChangeSet.
