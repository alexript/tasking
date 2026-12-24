---
schema: 1
id: SUB-01MAN4ZEPPBD1JJ2DJ46BTTEP5
kind: subtask
title: Проверить concurrency и атомарность adjust
priority: 800
parent: TSK-01MA4SA1MJC3FA8JXAZXYGGA8F
depends_on:
    - SUB-01MAN4ZEPPZY3FS9X4W4Q0R58S
created_at: 2026-12-24T23:08:01.6228992Z
updated_at: 2026-12-24T23:08:01.6228992Z
completed_at: null
reopened_at: null
deleted_at: null
---

Добавить тесты параллельных adjust/update, stale versions, rollback при ошибке среднего файла, watcher/reload и byte-identical no-op.

<!-- tasking-decompose:fingerprint=c8d58feb6fa999f50ce821e148c25433edc93b05eeb9888f9115487f6472274f:index=1 -->
