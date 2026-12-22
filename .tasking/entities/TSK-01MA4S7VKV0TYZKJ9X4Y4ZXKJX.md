---
schema: 1
id: TSK-01MA4S7VKV0TYZKJ9X4Y4ZXKJX
kind: task
title: Query AnalyzePriorities
priority: 300
parent: STO-01MA4S6K6EAHJYVR0XZ5DDRXGT
result: 'Коммит 93f8d3a. query.AnalyzePriorities (internal/query/priority_analysis.go): read-only анализ сущности (ID), ветки (AncestorID, потомки без самого предка) или всего проекта; фильтры kinds/include_done/include_deleted/min_score/limit; ID и AncestorID взаимоисключающие; unknown ID/ancestor → ErrEntityNotFound, invalid kind/negative limit/min_score вне [0,1] → ошибки. Наблюдения: parent_cycle и missing_parent (critical), ancestor_not_epic, missing_dependency, invalid_dependency (warning) со стабильными ID PA1:<rule>:<entity>[:qualifier], сортировка severity→rule→entity→detail. Рекомендации: переиспользованы 4 правила priority heuristics (parent_child/sibling/unblock/ready_order) на общем active-наборе с таргет-скоупом, фильтр MinScore, сортировка score desc→priority asc→ID→rule, обрезка до limit (DefaultAnalysisLimit=10, EffectivePriorityAnalysisOptions для отчёта defaults). Service-обёртка AnalyzePriorities под RLock на s.index (index обновляется Reload/ApplyExternal — freshness-тест: внешний WriteEntityAtomic + ApplyExternal убирает устаревшую рекомендацию). Тесты: project/entity/branch scope, наблюдения, unblock-правило, фильтры, детерминизм JSON, Effective-опции; gofmt/build/vet, go test ./..., -race query, coverage query+service 87.8%. Примечание: service.Create без input.Priority оставляет MaxInt64 (дефолт подставляет вызывающий слой) — учтено в тестах, не дефект.'
created_at: 2026-12-18T14:35:03.163053448Z
updated_at: 2026-12-22T08:34:46.2596477Z
completed_at: 2026-12-22T08:34:46.2596477Z
reopened_at: null
deleted_at: null
---

Добавить read-only анализ по optional ID/ancestor_id или всему проекту с kinds, include_done/deleted, min_score и limit. Результаты сортируются по severity/score, priority и ID с детерминированными tie-breakers; derived indexes обновляются после локальных и внешних изменений, candidate scan ограничен и предсказуем на больших fixtures.
