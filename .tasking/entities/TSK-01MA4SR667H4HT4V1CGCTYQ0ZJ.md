---
schema: 1
id: TSK-01MA4SR667H4HT4V1CGCTYQ0ZJ
kind: task
title: MCP tasking_decompose_task
priority: 400
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
created_at: 2026-12-18T14:43:58.279183749Z
updated_at: 2026-12-18T15:19:36.603470616Z
completed_at: null
deleted_at: null
---

Добавить typed mutation tool с parent `id`, `expected_version`, plan fingerprint и явным списком subtasks после возможного редактирования агентом; `dry_run:true` по умолчанию. Preview показывает create/no-op/conflicts, dependency graph и влияние на родителя/PickWork. При `dry_run:false` создавать всю пачку атомарно через service, не меняя parent title/description/priority/state; повтор по тому же плану не создаёт дубликатов, stale parent version отклоняет всю операцию.
