---
schema: 1
id: SUB-01MAN3WPMK82M9DTEY94B85ZCC
kind: subtask
title: Проверить external reload и lifecycle связей
priority: 800
parent: TSK-01MA4RPG4WHV7RSNXW2RGB55XT
depends_on:
    - SUB-01MAN3WPMKDP8G3CAXMY0V83D6
result: 'Добавлен `TestServiceRelatedExternalMarkdownUpdatesWatcherIndex`: внешняя atomic Markdown-запись добавляет и затем удаляет related_to; `ApplyExternal` с реальными path/entity/version обновляет Related обеих сторон без дубликатов, а Search index сразу находит внешнее имя. Существующий `TestServiceRelationsSurviveLifecycle` подтверждает стабильность rename/move/delete/restore и relink. Пройдены focused и полный go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit cdb5772 Test external related-link reloads.'
created_at: 2026-12-24T22:49:02.8678583Z
updated_at: 2026-12-24T23:01:48.946766Z
completed_at: 2026-12-24T23:01:48.946766Z
reopened_at: null
deleted_at: null
---

Добавить регрессии для внешних Markdown changes, watcher/reload/rebuild index и стабильности rename/move/delete/restore без дубликатов.

<!-- tasking-decompose:fingerprint=752a3979e8dfee2ef998c190ee8eb7b9bd7bbfb464c1931b5ab8196de7ff72aa:index=1 -->
