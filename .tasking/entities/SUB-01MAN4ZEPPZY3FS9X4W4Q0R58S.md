---
schema: 1
id: SUB-01MAN4ZEPPZY3FS9X4W4Q0R58S
kind: subtask
title: Покрыть edge-cases анализа приоритетов
priority: 800
parent: TSK-01MA4SA1MJC3FA8JXAZXYGGA8F
result: 'Добавлены тесты domain priority 0/1/max int64, пустого AnalyzePriorities и Unicode reasons. Существующие тесты подтверждают negative validation, равные scores, cycles, broken storage и done/deleted. Reason parent_child_mismatch теперь включает название родителя, сохраняя читаемый Unicode-контекст. Пройдены gofmt, focused и полный go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit 1d63d42 Test priority analysis edge cases.'
created_at: 2026-12-24T23:08:01.6228992Z
updated_at: 2026-12-24T23:18:18.9218296Z
completed_at: 2026-12-24T23:18:18.9218296Z
reopened_at: null
deleted_at: null
---

Добавить тесты для zero/negative/large priority, равных scores, пустого проекта, cycles/broken storage, done/deleted и Unicode reasons.

<!-- tasking-decompose:fingerprint=c8d58feb6fa999f50ce821e148c25433edc93b05eeb9888f9115487f6472274f:index=0 -->
