---
schema: 1
id: TSK-01MA0JVF94BSXHW5V16P918V6C
kind: task
title: Перейти на FindFrom без промежуточных срезов в fuzzy-адаптере
priority: 45
parent: STO-01MA0JRCCKE9NTVJF31G5STZBP
created_at: 2026-12-16T23:26:28.1323042Z
updated_at: 2026-12-17T11:40:18.970162188Z
completed_at: 2026-12-17T11:40:18.970162188Z
deleted_at: null
---

PLAN 5.2 обосновывает выбор sahilm/fuzzy API FindFrom (поиск по доменным структурам без промежуточного преобразования всего набора). query/fuzzy.go:40-53 собирает values := make([]string, len(ids)) для каждого из трёх полей и вызывает fuzzy.Find. Перейти на FindFrom или устранить промежуточные копии, сохранив веса и tie-breaker.
