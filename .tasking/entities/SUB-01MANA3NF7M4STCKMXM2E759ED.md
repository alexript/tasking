---
schema: 1
id: SUB-01MANA3NF7M4STCKMXM2E759ED
kind: subtask
title: Проверить параллельные запуски и outcomes регрессий
priority: 780
parent: TSK-01MA4VD07N0VSTKYJ6V8QHGJ0G
depends_on:
    - SUB-01MANA3NF7KCKT1626XQR7ZSFA
result: 'Добавлена таблица counts и приоритета overall status для pass/fail/blocked/skipped/not_run. Parallel RecordRegressionRun проверен через 8 goroutines и два независимых Service: все запуски сохранены с уникальными ID и одинаковым digest, версия плана, readiness и PickWork не изменились, проект валиден. Неизменность старого run подтверждена существующей побайтной проверкой. Полный go test ./..., go vet ./... и go build . прошли. Коммит 4a12d29.'
created_at: 2026-12-25T00:37:42.503351Z
updated_at: 2026-12-25T00:57:03.4326931Z
completed_at: 2026-12-25T00:57:03.4326931Z
reopened_at: null
deleted_at: null
---

Покрыть parallel RecordRun, неизменные старые run digests, counts всех outcomes и отсутствие влияния на readiness/PickWork.

<!-- tasking-decompose:fingerprint=6ea91cd8ad47619b4529e5b1ce8651908751ba3fd85269150ac62e383b925a61:index=2 -->
