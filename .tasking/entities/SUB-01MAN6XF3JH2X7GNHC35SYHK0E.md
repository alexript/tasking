---
schema: 1
id: SUB-01MAN6XF3JH2X7GNHC35SYHK0E
kind: subtask
title: Покрыть edge-cases планирования декомпозиции
priority: 800
parent: TSK-01MA4SS7F4VC4XV54JC2Q18C9V
result: 'Добавлены `TestPlanDecompositionMixedUnicodeContent` для prose + Unicode list и `TestPlanDecompositionWithDependencyCycleIsReadOnly` для цикла без изменения индекса. Существующие тесты покрывают короткие/длинные descriptions, отсутствие плана, existing children, duplicate titles, wrong kind, done/deleted и stale versions в service. Пройдены focused и полный go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit 0488e49 Test decomposition planning edge cases.'
created_at: 2026-12-24T23:41:53.6508141Z
updated_at: 2026-12-24T23:49:16.3221513Z
completed_at: 2026-12-24T23:49:16.3221513Z
reopened_at: null
deleted_at: null
---

Добавить тесты коротких/длинных Unicode descriptions, списков и смешанных компонентов, отсутствия плана, существующих детей, duplicate titles, dependency cycles и done/deleted/wrong kind/stale versions.

<!-- tasking-decompose:fingerprint=1a3b6eaf95202d9514ace53195130b902cb6a5bc83a0103e03350cfb7a367001:index=0 -->
