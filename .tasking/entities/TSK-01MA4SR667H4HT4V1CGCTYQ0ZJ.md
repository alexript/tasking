---
schema: 1
id: TSK-01MA4SR667H4HT4V1CGCTYQ0ZJ
kind: task
title: MCP tasking_decompose_task
priority: 400
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
result: |-
    Реализован typed tool tasking_decompose_task (коммит 4a727d0).

    ## Что сделано
    - internal/service/decompose.go: service.CreateSubtaskBatch(ctx, parentID, expected *storage.Version, drafts []SubtaskBatchDraft) → SubtaskBatchResult {created, no_ops}. Транзакционность под project lock: reloadForWrite → проверка родителя (exists/not_found, expected_version → version_conflict, ValidateParentAvailability → invalid_parent для done/deleted) → dedup-скан активных детей по marker в описании (no-op вместо дубликата) → staging: валидация черновиков (negative priority, unknown dependency index, self-dep, циклы по индексам через DFS → domain.ErrDependencyCycle) ДО первой записи → создание domain.NewEntity(KindSubtask) с наследованием priority родителя при nil, разрешение depends_on индексов в реальные ID пакетной пачки, marker добавляется в описание → запись всех новых файлов (WriteEntityResourceAtomic с пустой expected-версией, sorted создание), index.Apply, synchronizeCompletion родителя, один ChangeSet "decompose_task" → один git-коммит. Parent title/description/priority/state не меняются. Ошибка записи → reloadLocked (индекс согласован с диском).
    - internal/mcpserver/decompose_tools.go: DecomposeTaskInput {id, expected_version, fingerprint, subtasks[] {title, description, priority, depends_on[] индексы}, dry_run (*bool, nil→true)}. Обработчик: PlanDecomposition (валидация unknown/kind/state) → fingerprint mismatch → invalid_argument; пустой subtasks + fingerprint → применяются planned drafts; пустой subtasks без fingerprint → invalid_argument. Preview: planned[] {index, title, description, priority, depends_on, action create|no_op, existing_id/state} + parent view, parent_metrics (EntityPriorityMetrics) и impact {parent_leaves_pick_work (pending>0 и нет активных детей и PickWork-позиция была), projected_children, projected_parent_state open}. Apply: CreateSubtaskBatch → created views, planned с no_op по маркерам; dry-run не пишет.
    - Регистрация в registerWriteTools.

    ## Тесты
    - service (decompose_test.go): атомарное создание 3 subtask (наследование priority 15, явная 7, deps на реальные ID batch, marker в description); parent не изменён (title/priority), state open, validate чист; повтор с теми же маркерами → created=0, no_ops=3, без дубликатов (entity count не изменился); stale версия → version_conflict без записей; цикл → ErrDependencyCycle; unknown dependency index и negative priority → ошибка без записей; unknown parent → not_found; завершённый родитель → отказ.
    - mcpserver (decompose_tools_test.go): dry-run по fingerprint без subtasks → 3 planned create, impact (leaves pick work, projected 3, state open), диск не изменён; apply с отредактированным списком (deps [0,1], priority 7) → created=3, parent без изменений, validate чист, 3 subtask на диске; повтор той же пачки → created=0, все planned no_op с existing_id/state; ошибки: unknown → not_found, story → invalid_argument, done → invalid_argument, пустой список без fingerprint → invalid_argument, неверный fingerprint → invalid_argument, stale expected_version при apply → version_conflict без записей.
    - Проверки: gofmt, go test ./..., go test -race (mcpserver+service), go vet, go build, coverage 83.9% (check-coverage OK); decomposeTaskTool 94.7%, CreateSubtaskBatch 81.3%.

    ## Документация
    - README.md: tool в Write-списке + абзац (fingerprint, dedup, impact, атомарность).
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z (7.2): строка про tasking_decompose_task и service.CreateSubtaskBatch.
created_at: 2026-12-18T14:43:58.279183749Z
updated_at: 2026-12-22T10:19:49.654033692Z
completed_at: 2026-12-22T10:19:49.654033692Z
reopened_at: null
deleted_at: null
---

Добавить typed mutation tool с parent `id`, `expected_version`, plan fingerprint и явным списком subtasks после возможного редактирования агентом; `dry_run:true` по умолчанию. Preview показывает create/no-op/conflicts, dependency graph и влияние на родителя/PickWork. При `dry_run:false` создавать всю пачку атомарно через service, не меняя parent title/description/priority/state; повтор по тому же плану не создаёт дубликатов, stale parent version отклоняет всю операцию.
