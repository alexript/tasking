---
schema: 1
id: TSK-01MA4VABQZADVHDHSJVP21PVMC
kind: task
title: Доменная модель планов и cases
priority: 100
parent: STO-01MA4V96ZNABX9YFH0SMV2EN3K
created_at: 2026-12-18T15:11:22.367615155Z
updated_at: 2026-12-18T15:20:30.432303663Z
completed_at: null
deleted_at: null
---

Ввести RegressionPlan и RegressionCase со стабильными RPL/case IDs, связью только с task/subtask/bug и правилами обязательных title/expected/steps, priority и enabled/position. Разрешить несколько планов на сущность, сохранять IDs при редактировании/reorder, отклонять duplicate IDs и пустые enabled cases; deleted parent read-only, done не запрещает работу с планами.
