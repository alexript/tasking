---
schema: 1
id: TSK-01MA4SPYS758C5GVP9ZTQF7WG1
kind: task
title: Эвристики трудоёмкости по описанию
priority: 200
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
result: 'Добавлены локальные query.TaskComplexity и service.TaskComplexity с версией complexity-v1: score [0,1], independent_results, work_list, multiple_components, cross_dependencies, unclear_acceptance и context_volume с weights/contributions и field/text evidence. Реализованы Unicode-safe snippets, applicable=false для неподходящих сущностей, детерминированность и read-only поведение; сети/LLM нет. Обновлён PLAN, добавлены тесты; также стабилизирован preview tie-breaker fixture. Коммит: ac401d7. Полный coverage test, go vet ./..., go build . и порог coverage проходят, итог 83.3%; race недоступен на windows/arm64.'
created_at: 2026-12-18T14:43:17.927225225Z
updated_at: 2026-12-22T01:37:46.6057404Z
completed_at: 2026-12-22T01:37:46.6057404Z
reopened_at: null
deleted_at: null
---

Реализовать версионированный локальный complexity score для активных task по title/description/result и структурным признакам: несколько независимых результатов, списки работ, разные компоненты, кросс-зависимости, неясные критерии приёмки и объём контекста. Возвращать score, matched signals и конкретные text evidence; это оценка сложности описания, не прогноз часов и не доменная ошибка. Запретить скрытые LLM/сетевые вызовы и автоматические изменения сущностей.
