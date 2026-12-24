---
schema: 1
id: SUB-01MAN3WPMKDP8G3CAXMY0V83D6
kind: subtask
title: Покрыть параллельные Link/Unlink и stale versions
priority: 800
parent: TSK-01MA4RPG4WHV7RSNXW2RGB55XT
result: 'Добавлен `TestServiceRelatedConcurrentBidirectionalWrites`: два Service instances для одного проекта выполняют параллельные Link A→B/B→A и затем Unlink в обоих направлениях; проверяются отсутствие ошибок, дубликатов и проблем Validate, итоговые множества связей после reload. Добавлен `TestServiceUnlinkRelatedVersionConflictPreservesRelation`: stale expected_version отклоняется без удаления связи. Существующие Link conflict/lifecycle тесты сохранены. Пройдены gofmt, focused и полный go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit a332504 Test concurrent related-link writes.'
created_at: 2026-12-24T22:49:02.8678583Z
updated_at: 2026-12-24T22:56:14.4660215Z
completed_at: 2026-12-24T22:56:14.4660215Z
reopened_at: null
deleted_at: null
---

Добавить concurrency-тесты для Link A→B/B→A и Link/Unlink, ожидаемых version conflicts, отсутствия дубликатов и частичных записей.

<!-- tasking-decompose:fingerprint=752a3979e8dfee2ef998c190ee8eb7b9bd7bbfb464c1931b5ab8196de7ff72aa:index=0 -->
