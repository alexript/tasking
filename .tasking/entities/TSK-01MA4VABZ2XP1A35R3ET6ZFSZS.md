---
schema: 1
id: TSK-01MA4VABZ2XP1A35R3ET6ZFSZS
kind: task
title: Запуски и сводка регрессионных проверок
priority: 200
parent: STO-01MA4V96ZNABX9YFH0SMV2EN3K
created_at: 2026-12-18T15:11:22.594287388Z
updated_at: 2026-12-18T15:20:30.638599726Z
completed_at: null
deleted_at: null
---

Реализовать append-only RecordRun по digest плана с результатом каждого enabled case, timestamps и summary, отклоняя unknown/duplicate/missing case IDs без частичной записи. Вычислять pass/fail/blocked/skipped/not_run counts, overall status и latest run детерминированно; disabled cases сохраняются как skipped/not_run по контракту, новая версия плана не переписывает прежние запуски.
