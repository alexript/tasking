---
schema: 1
id: TSK-01MA4SA1Q0F3BMFQPMD2T4P2RF
kind: task
title: Сквозной stdio MCP сценарий приоритетов
priority: 800
parent: STO-01MA4S6KEBWFRBE8WNSBZB1SXX
result: 'Добавлен `TestPriorityToolsStdioEndToEnd` с реальным client к заново собранному бинарнику: tools/list и typed schemas → analyze ancestor → adjust dry run → повторный analyze без изменений → apply → get/ready/pick_work → повторный no-op → stale expected_version conflict и подтверждение неизменного storage. Проверяются before/after impact, выбранная работа и отсутствие partial write; JSON-RPC успешно инициализируется без логов в stdout. Пройдены focused и полный go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit 9f80405 Test priority tools through stdio MCP.'
created_at: 2026-12-18T14:36:14.944777269Z
updated_at: 2026-12-24T23:40:58.7715719Z
completed_at: 2026-12-24T23:40:58.7715719Z
reopened_at: null
deleted_at: null
---

Через реальный stdio client к заново собранному бинарнику выполнить tools/list → analyze по ветви → adjust dry run → повторный анализ без изменений → явный apply → verify get/ready/pick_work → повторный no-op apply → stale conflict. Проверить typed schemas, before/after impact, атомарность и отсутствие логов в stdout.
