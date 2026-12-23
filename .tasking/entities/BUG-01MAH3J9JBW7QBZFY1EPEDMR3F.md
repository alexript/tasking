---
schema: 1
id: BUG-01MAH3J9JBW7QBZFY1EPEDMR3F
kind: bug
title: decompose_task отклоняет fingerprint плана, построенного с refinement
priority: 400
parent: TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0
created_at: 2026-12-23T09:26:24.075648745Z
updated_at: 2026-12-23T09:26:24.075648745Z
completed_at: null
reopened_at: null
deleted_at: null
---

Что делали: tasking_plan_decomposition для TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0 с refinement (3 осмысленных черновика), затем tasking_decompose_task с возвращённым fingerprint и пустым списком subtasks (и вариант с кастомными subtasks) — оба раза invalid_argument "plan fingerprint does not match the current task". Повторный plan_decomposition без refinement даёт другой fingerprint, и apply с ним проходит успешно. Ожидание: fingerprint из ответа plan_decomposition принимается decompose_task; черновики refinement-плана применимы (refinement, видимо, не сохраняется и не участвует в пересчёте при apply). Блокер: refinement-декомпозиция непригодна, декомпозиция без refinement даёт фрагменты предложений (обрывок описания как отдельная подзадача). Влияние: обходной путь — ручное создание подзадач tasking_create + set_dependencies.
