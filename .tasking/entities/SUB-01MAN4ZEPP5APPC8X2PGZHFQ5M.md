---
schema: 1
id: SUB-01MAN4ZEPP5APPC8X2PGZHFQ5M
kind: subtask
title: Проверить invariants после adjust
priority: 800
parent: TSK-01MA4SA1MJC3FA8JXAZXYGGA8F
depends_on:
    - SUB-01MAN4ZEPPBD1JJ2DJ46BTTEP5
result: 'Добавлен `TestApplyPriorityChangesPreservesReadinessDependenciesAndCompletion`: batch apply не меняет completed_at, depends_on или ready/blocked состояние; PickWork выбирает Third после изменения приоритетов и снова First после Reopen зависимости. Проверены Complete/Reopen и сохранение lifecycle invariants. Focused и полный go test ./..., go vet ./..., go build проходят. Race недоступен на windows/arm64. Код: commit 1103935 Test lifecycle invariants after priority changes.'
created_at: 2026-12-24T23:08:01.6228992Z
updated_at: 2026-12-24T23:31:40.236124Z
completed_at: 2026-12-24T23:31:40.236124Z
reopened_at: null
deleted_at: null
---

Проверить неизменность readiness, dependencies и completion при любых priority adjust операциях.

<!-- tasking-decompose:fingerprint=c8d58feb6fa999f50ce821e148c25433edc93b05eeb9888f9115487f6472274f:index=2 -->
