---
schema: 1
id: TSK-01MA4VABZ2XP1A35R3ET6ZFSZS
kind: task
title: Запуски и сводка регрессионных проверок
priority: 200
parent: STO-01MA4V96ZNABX9YFH0SMV2EN3K
result: 'Добавлены append-only service.RecordRegressionRun, ListRegressionRuns, LatestRegressionRun и SummarizeRegressionRun. Реализованы SHA-256 digest canonical плана, started/finished timestamps, нормализация результатов в порядке cases, disabled skipped/not_run, отклонение unknown/duplicate/missing/stale без частичной записи, counts и overall status. Обновление плана не меняет прежние runs. Storage сохраняет timestamps и читает старые runs через created_at fallback. Обновлён PLAN, добавлены тесты. Коммит: 7bf34f1. go test ./..., go vet ./..., go build . и coverage 83.2% проходят; race недоступен на windows/arm64.'
created_at: 2026-12-18T15:11:22.594287388Z
updated_at: 2026-12-22T02:01:28.1804632Z
completed_at: 2026-12-22T02:01:28.1804632Z
reopened_at: null
deleted_at: null
---

Реализовать append-only RecordRun по digest плана с результатом каждого enabled case, timestamps и summary, отклоняя unknown/duplicate/missing case IDs без частичной записи. Вычислять pass/fail/blocked/skipped/not_run counts, overall status и latest run детерминированно; disabled cases сохраняются как skipped/not_run по контракту, новая версия плана не переписывает прежние запуски.
