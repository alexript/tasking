---
schema: 1
id: TSK-01MA4T7FGFA5TMGQH023XV7K64
kind: task
title: Оркестрация service write → Git commit
priority: 0
parent: STO-01MA4T5D5RK04NT5KRHFPA82QJ
result: 'В `internal/storage/changeset.go` введены typed `ChangeSet`, `ResourceChange` и added/modified/removed kinds с operation, entity/document/resource IDs, canonical bytes, modes, defensive cloning, duplicate-path validation и детерминированным преобразованием в `domain.CommitChange`. `WriteEntityResourceAtomic`, `WriteDocumentResourceAtomic` и общий `WriteResourceAtomic` возвращают точные bytes и фактический change kind из той же сериализации/атомарной записи; no-op возвращает пустое изменение, пути вне project отклоняются до записи. В `internal/service/write.go` добавлены общий `WriteDecorator` и generic `RunWrite`: после успешного resource write весь ChangeSet передаётся ровно одному `domain.Committer.Commit`; request builder не может подменить operation/paths/bytes. Read-only/no-op/nil committer не создают вызовов. Storage errors возвращаются без переклассификации, ошибки builder/Git — как typed `GitCommitError` с `errors.Is(ErrGitCommit)` и исходной причиной; generic result resource write возвращается вызывающему даже при Git failure, файл не откатывается. Тесты проверяют canonical entity/document bytes, added/modified/no-op, ordering, одну batch-фиксацию, no-op/storage failure и сохранность ресурса после Git failure. PLAN описывает контракт. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; покрытие 84.4%.'
created_at: 2026-12-18T14:52:19.343304094Z
updated_at: 2026-12-18T16:55:15.994659171Z
completed_at: 2026-12-18T16:55:15.994659171Z
deleted_at: null
---

Добавить общий декоратор записывающих service-операций, который получает от storage точный ChangeSet: operation, entities/documents/resources, added/modified/removed paths и canonical bytes. После успешного resource commit вызывает GitCommitter один раз для всего ChangeSet; read-only/no-op не создаёт коммитов, ошибки классифицируются отдельно от ошибок хранилища и не откатывают уже прочитанные сущности.
