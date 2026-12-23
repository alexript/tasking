---
schema: 1
id: BUG-01MAH3J9JBW7QBZFY1EPEDMR3F
kind: bug
title: decompose_task отклоняет fingerprint плана, построенного с refinement
priority: 400
parent: TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0
result: 'Коммит 0825faa. Причина: tasking_decompose_task пересчитывал план через PlanDecomposition с пустым DecompositionOptions (без refinement), поэтому fingerprint плана, построенного с refinement, никогда не совпадал. Исправление: DecomposeTaskInput получил поле refinement, которое передаётся в PlanDecomposition при пересчёте, — одинаковый refinement воспроизводит тот же fingerprint (dry-run и повторный apply дают no_op по маркерам); сообщение об ошибке несовпадения теперь содержит текущий fingerprint и подсказку «pass the same refinement used for planning». Тесты: TestDecomposeTaskToolAppliesRefinementPlan (план с refinement → apply → повторный apply = no_op) и TestDecomposeTaskToolFingerprintMismatchExplainsRefinement (подсказка в ошибке). MCP-схема и README обновлены. Осталось вне бага: без refinement планировщик нарезает описание на фрагменты предложений — это эвристика planner, а не блокер (refinement — штатное средство). go test ./internal/mcpserver (вкл. -race), vet, build — зелёные.'
created_at: 2026-12-23T09:26:24.075648745Z
updated_at: 2026-12-23T09:34:10.262640172Z
completed_at: 2026-12-23T09:34:10.262640172Z
reopened_at: null
deleted_at: null
---

Что делали: tasking_plan_decomposition для TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0 с refinement (3 осмысленных черновика), затем tasking_decompose_task с возвращённым fingerprint и пустым списком subtasks (и вариант с кастомными subtasks) — оба раза invalid_argument "plan fingerprint does not match the current task". Повторный plan_decomposition без refinement даёт другой fingerprint, и apply с ним проходит успешно. Ожидание: fingerprint из ответа plan_decomposition принимается decompose_task; черновики refinement-плана применимы (refinement, видимо, не сохраняется и не участвует в пересчёте при apply). Блокер: refinement-декомпозиция непригодна, декомпозиция без refinement даёт фрагменты предложений (обрывок описания как отдельная подзадача). Влияние: обходной путь — ручное создание подзадач tasking_create + set_dependencies.
