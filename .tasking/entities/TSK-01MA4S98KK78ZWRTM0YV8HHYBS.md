---
schema: 1
id: TSK-01MA4S98KK78ZWRTM0YV8HHYBS
kind: task
title: MCP tasking_analyze_priorities
priority: 300
parent: STO-01MA4S6KBND5RG3QB4NA572A9Y
result: 'Коммит 78b522b. Typed read tool tasking_analyze_priorities (internal/mcpserver/priority_tools.go, регистрация в read_tools.go): вход optional id/ancestor_id/kinds/include_done/include_deleted/min_score/limit; валидация на MCP-уровне (invalid kind, limit<0, min_score вне [0,1], id+ancestor_id взаимоисключающие → invalid_argument). Output: scope {entity_id, ancestor_id, entities}, algorithm_version, observations (query.PriorityAnalysisObservation со стабильными ID и severity), recommendations (PriorityRecommendationView: ID, algorithm_version, rule, EntityView с version/state, current/suggested, score, reasons, factors), defaults из query.EffectivePriorityAnalysisOptions. Unknown ID/ancestor → not_found с entity_id через classifyError; stdout остаётся JSON-RPC. Тесты (priority_tools_test.go): header/defaults, parent_child-рекомендация с evidence, детерминизм повторного вызова, entity/branch scope, missing_dependency-наблюдение через hand-written external файл с Reload, фильтры min_score/limit/kinds с эхо defaults, ошибки not_found/invalid_argument; tool добавлен в TestReadOnlyTools. README: tool в списке Read + абзац контракта. Проверки: gofmt, build, vet, go test ./internal/mcpserver/, -race mcpserver+query, полный go test ./... — чисто.'
created_at: 2026-12-18T14:35:49.235295621Z
updated_at: 2026-12-22T08:41:24.953402465Z
completed_at: 2026-12-22T08:41:24.953402465Z
reopened_at: null
deleted_at: null
---

Зарегистрировать typed read tool с optional id/ancestor_id и фильтрами анализа. Output содержит scope, algorithm version, observations, recommendations со stable IDs/current/suggested/score/reasons и применённые defaults; повторный вызов воспроизводит порядок. Unknown ID, неверные filters и storage errors возвращаются структурированно, stdout остаётся JSON-RPC.
