---
schema: 1
id: TSK-01MAP5GD9AQYP7NE89X6SZNQBH
kind: task
title: Устранить флаки тестов под полным race-прогоном
priority: 10
parent: STO-01MAP5FQJY39KETWEJ6HQQHNPW
created_at: 2026-12-25T08:36:31.658718827Z
updated_at: 2026-12-25T09:56:08.337479474Z
completed_at: 2026-12-25T09:56:08.337479474Z
reopened_at: null
deleted_at: null
---

## Что сделать

Собрать список тестов, падающих по таймауту только под полным параллельным go test -race ./... и не воспроизводящихся в изоляции. Первый подтверждённый: TestTerminalExitDoesNotWaitForGrandchild (internal/acp, security_test.go:153, context deadline exceeded на WaitForTerminalExitResponse; в изоляции -count=3 проходит 3/3).

Для каждого: найти причину недетерминизма и устранить (запасные таймауты, синхронизация через каналы вместо sleep, изоляция от соседних пакетов).

## Проверки

≥3 полных прогона go test -race ./... подряд без единичных падений.
