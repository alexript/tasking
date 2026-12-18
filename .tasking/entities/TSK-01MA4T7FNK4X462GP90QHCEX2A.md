---
schema: 1
id: TSK-01MA4T7FNK4X462GP90QHCEX2A
kind: task
title: HEAD/ref concurrency и границы репозитория
priority: 0
parent: STO-01MA4T5D5RK04NT5KRHFPA82QJ
result: '`gitcommit.Committer` теперь сериализует записи через in-process mutex и отдельный repository flock `tasking.lock` в Git metadata; lock приобретается после валидации и до чтения HEAD, ожидание поддерживает context cancellation. PLAN фиксирует порядок project lock → repository lock. Initial/unborn symbolic HEAD и detached hash HEAD поддержаны; перед ref update повторно сверяются target и HEAD, затем используется `CheckAndSetReference` с прежним ref, без force/reset/rebase. При externally moved HEAD возвращается `ErrHeadConflict`, пользовательский ref сохраняется; retry с актуальным ExpectedHead строит tree от нового HEAD и имеет внешний коммит родителем. Detached commit обновляет только HEAD и не меняет branch ref. Тесты под race проверяют conflict/retry и сохранность user commit/tree, detached HEAD, восемь конкурентных коммитов через независимые adapter instances с одной цепочкой и всеми файлами, а также timeout ожидания flock без изменения HEAD. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; общее покрытие 84.4%, `internal/gitcommit` 79.6%.'
created_at: 2026-12-18T14:52:19.507955694Z
updated_at: 2026-12-18T17:10:59.741560136Z
completed_at: 2026-12-18T17:10:59.741560136Z
deleted_at: null
---

Сериализовать Tasking Git-записи отдельным repository lock с зафиксированным порядком относительно project lock. Поддержать initial/unborn branch и detached HEAD, ожидать прежний HEAD при ref update, останавливаться на externally moved HEAD без force/reset/rebase; повтор после conflict строится на актуальном HEAD и сохраняет пользовательские коммиты.
