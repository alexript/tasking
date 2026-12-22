---
schema: 1
id: TSK-01MA4S98N9EN7M7VHPME5ZYD9D
kind: task
title: MCP tasking_adjust_priorities
priority: 400
parent: STO-01MA4S6KBND5RG3QB4NA572A9Y
result: |-
    Реализован typed tool tasking_adjust_priorities (коммит 5a03bc0).

    ## Что сделано
    - internal/mcpserver/adjust_tools.go: AdjustPrioritiesInput {changes[] {id, priority, expected_version}, recommendation_ids[], dry_run (*bool; nil → true)}. Обработчик: Reload → service.PlanPriorityChanges (RLock-нормализация: unknown/not_found, negative/duplicates/mixed/unknown recommendation → invalid_argument, stale version → version_conflict) → service.PreviewPriorityChanges (query.PreviewPriorityChanges) → output. Dry-run: preview (реальные изменения) + no_ops + applied пуст; dry_run=false: service.ApplyPriorityChanges (атомарно под project lock, revalidation, один коммит) → applied из result с новыми версиями, no_ops из result, preview пуст.
    - Элемент AdjustPriorityEntityChange: entity view (с версией), previous_priority, priority, before/after query.PriorityMetrics, no_op, recommendation_id. Ranking impact: query.PriorityChangePreview (sibling/branch/ready_work/pick_work) в поле ranking.
    - Конфликты: stale version/invalid item отклоняют всю операцию как structured ошибки (version_conflict/invalid_argument/not_found) без частичных записей; повторный apply идемпотентен.
    - Регистрация в registerWriteTools.

    ## Тесты (adjust_tools_test.go)
    - DryRun: default dry_run=true; preview=2 (first 10→5, third 30→5 с перестановкой sibling-порядка), no_ops=1 (second 20), applied пуст; before/after metrics корректны; entity view с версией; Ranking.Sibling непуст при перестановке; диск не изменён (fresh service.Open priority=10).
    - Apply: dry_run=false → applied=2 (entity view post-apply priority=5, версия из result), no_ops=1, preview пуст; диск обновлён (5/40); validate без issues; повторный apply → applied=0, no_ops=3.
    - Recommendations: recommendation_ids + dry_run=false → applied=1 с suggested priority и recommendation_id.
    - Ошибки: stale expected_version → version_conflict (и диск не изменён — second priority 20), unknown entity → not_found, negative priority → invalid_argument, unknown recommendation → invalid_argument, mixed changes+recommendation_ids → invalid_argument.
    - Проверки: gofmt, go test ./..., go test -race (mcpserver+service), go vet, go build, coverage 83.9% (check-coverage OK); adjustPrioritiesTool 93.6%.

    ## Документация
    - README.md: tool в Write-списке + абзац (dry_run, before/after, ranking impact, конфликты).
    - План-документ DOC-01MAC8TJ9VF5KXW9BJE899823Z: описание tool в абзаце ApplyPriorityChanges.
created_at: 2026-12-18T14:35:49.28921388Z
updated_at: 2026-12-22T10:07:59.307641602Z
completed_at: 2026-12-22T10:07:59.307641602Z
reopened_at: null
deleted_at: null
---

Зарегистрировать typed tool со списком changes или recommendation IDs и `dry_run` по умолчанию true. Output разделяет preview/applied, per-entity before/after, no-ops, ranking impact, versions и conflicts; `dry_run:false` требует явного подтверждения вызывающей стороны и применяет batch атомарно. Любой stale version/invalid item отклоняет всю операцию без частичных записей.
