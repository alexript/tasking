---
schema: 1
id: TSK-01MA4RMWK5A5N0JZFQK1MR63TF
kind: task
title: Query FindSimilar и производительность
priority: 300
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
result: 'Реализовано в коммите 446d304. Candidate scan в query.SimilarCandidates ограничен union-ом index.ByKind только допустимых kinds (task/subtask/bug) вместо полного ByID — стоимость скана пропорциональна числу кандидатов ранжирования, а не всем сущностям проекта; повторный обход branch (entityAncestry) кэшируется по ParentID внутри вызова (для эпиков и корневых сущностей считается напрямую, кэш-коллизии исключены). Свежесть derived index после create/update/move/delete/restore и внешних событий watcher покрыта service-тестами: TestSimilarCandidatesTracksProjectMutations (update переименовывает кандидата вниз ранжирования, AncestorID опустевает после move, done исключается после Complete, delete/restore симметричны) и TestSimilarCandidatesTracksExternalWatcher (внешнее создание через WriteEntityAtomic + ApplyExternal добавляет кандидата, внешнее rename с MinScore 0.4 исключает, Removed удаляет). Fixtures: TestSimilarCandidatesUnicodeAndEmptyDescriptions (NFD/NFC-нормализация café и кириллица, пустые описания без NaN, kind-only score 0.1 с tie-break по ID), TestSimilarCandidatesEqualScoresBreakByID (равные scores при одинаковых title/priority/created_at сортируются по возрастанию ID). BenchmarkSimilarCandidates (100/1000/10000 tasks) фиксирует предсказуемую линейную стоимость: ~1.1ms/11.8ms/104ms, ~35 allocs на кандидата. gofmt, go test ./..., go vet ./..., go build . и coverage 83.4% (порог 60%) проходят; go test -race ./... падает только на существующих даты-рейсах internal/tui (воспроизводятся на чистом HEAD, заведены TSK-01MAE8WD48G12GXKR7TAMXAZWV + BUG-01MAE8WS3C004VNZ8ZPFJSNJRY).'
created_at: 2026-12-18T14:24:41.573016919Z
updated_at: 2026-12-22T07:01:52.99360551Z
completed_at: 2026-12-22T07:01:24.279706201Z
reopened_at: null
deleted_at: null
---

Вынести поиск в query/application service поверх актуального derived index без записи в Markdown. Обеспечить корректное обновление после create/update/move/delete/restore/external watcher, ограничение candidate scan до ранжирования и предсказуемую стоимость на большом fixture. Добавить fixtures для Unicode, пустых описаний, deleted/done и равных scores.
