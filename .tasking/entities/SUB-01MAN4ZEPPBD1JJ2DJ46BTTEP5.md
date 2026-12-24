---
schema: 1
id: SUB-01MAN4ZEPPBD1JJ2DJ46BTTEP5
kind: subtask
title: Проверить concurrency и атомарность adjust
priority: 800
parent: TSK-01MA4SA1MJC3FA8JXAZXYGGA8F
depends_on:
    - SUB-01MAN4ZEPPZY3FS9X4W4Q0R58S
result: 'Добавлен `TestApplyPriorityChangesConcurrentAndByteIdenticalNoOp`: два Service instances выполняют 12 параллельных batch apply; reload подтверждает все значения и отсутствие ошибок Validate. Повторный apply даёт 3 no-op и оставляет три Markdown файла byte-identical. Существующий stale-version test подтверждает отсутствие partial writes, а storage atomic tests покрывают rollback. Пройдены focused и полный go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit 252cd11 Test concurrent priority updates and no-op writes.'
created_at: 2026-12-24T23:08:01.6228992Z
updated_at: 2026-12-24T23:25:41.62816Z
completed_at: 2026-12-24T23:25:41.62816Z
reopened_at: null
deleted_at: null
---

Добавить тесты параллельных adjust/update, stale versions, rollback при ошибке среднего файла, watcher/reload и byte-identical no-op.

<!-- tasking-decompose:fingerprint=c8d58feb6fa999f50ce821e148c25433edc93b05eeb9888f9115487f6472274f:index=1 -->
