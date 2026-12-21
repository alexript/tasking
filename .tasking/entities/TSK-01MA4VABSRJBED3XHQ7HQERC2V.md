---
schema: 1
id: TSK-01MA4VABSRJBED3XHQ7HQERC2V
kind: task
title: Markdown storage планов и запусков
priority: 100
parent: STO-01MA4V96ZNABX9YFH0SMV2EN3K
result: 'Реализовано Markdown-хранилище регрессионных ресурсов (коммит 3f1bf0d). Схема: schema 1, планы в .tasking/regressions/plans/RPL-*.md (id, entity_id, title, cases[{id,title,preconditions,steps,expected,priority,enabled}], created_at/updated_at/deleted_at; description в body), запуски в .tasking/regressions/runs/RRN-*.md (id, plan_id, entity_id, plan_digest, results[{case_id,status,note}], created_at; summary в body). Для запусков введён доменный тип RegressionRun + RegressionCaseResult со статусами not_run/pass/fail/blocked/skipped (domain.regression.go), NewRegressionRun/Validate/Clone. Сериализация детерминирована (cases и results в порядке плана/результатов, без перестановок), body с нормализацией переводов строк. Строгий parse: KnownFields(true) отклоняет unknown fields, неверные schema/ID/timestamps (created_at/updated_at обязательны), недопустимые статусы, пустой plan_digest, дубликаты case IDs в результатах. Atomic writes через WriteResourceAtomic с expected-version (WriteRegressionPlanAtomic/WriteRegressionRunAtomic + Resource-варианты). Project загрузил Plans/PlanVersions/Runs/RunVersions + rebuildable индексы PlansByEntity и RunsByPlan (сортировка, пересчёт на каждом reload — external reload работает через существующий reloadLocked); issues parse/invalid_filename/duplicate_id. ChangeSet расширен RegressionPlans/RegressionRuns с глубоким Clone. 4 новых l10n-ключа в 9 локалях. Тесты storage/regression_test.go: round-trip обоих типов, strict-отклонения, LoadProject с индексами и broken-файлом, идемпотентная запись + version conflict, ChangeSet clone. gofmt, go test ./..., -race (storage, domain), vet, build, coverage 83.6% — проходят.'
created_at: 2026-12-18T15:11:22.42438069Z
updated_at: 2026-12-21T10:31:49.971525925Z
completed_at: 2026-12-21T10:31:49.971525925Z
reopened_at: null
deleted_at: null
---

Определить строгие schema/front matter для `.tasking/regressions/plans` и `runs`, произвольный Markdown description/summary и детерминированную сериализацию без не связанных перестановок. Реализовать atomic writes, project lock, strict unknown fields/IDs/timestamps, rebuildable entity/plan indexes, external reload и ChangeSet для автоматических Git-коммитов.
