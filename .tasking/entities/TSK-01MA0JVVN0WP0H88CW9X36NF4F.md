---
schema: 1
id: TSK-01MA0JVVN0WP0H88CW9X36NF4F
kind: task
title: Детерминировать порядок blocked_candidates в PickWork
priority: 15
parent: STO-01MA0JS0HMXS1A6CCWCXNXVNJ4
created_at: 2026-12-16T23:26:40.8004357Z
updated_at: 2026-12-17T07:43:41.562135143Z
completed_at: 2026-12-17T07:43:41.562135143Z
deleted_at: null
---

service/work.go:63 обходит entities (map) в случайном порядке и заполняет BlockedCandidates; сортировка выполняется только в ветке пустого ranked (work.go:102-113). При наличии основного кандидата порядок заблокированных недетерминирован — нарушает воспроизводимость рекомендации (PLAN 5.4/7.3). Тест TestStageTwoEndToEnd не ловит: ровно один заблокированный. Добавить стабильную сортировку (приоритет/ID) для blocked_candidates во всех ветках и тест на нескольких заблокированных.
