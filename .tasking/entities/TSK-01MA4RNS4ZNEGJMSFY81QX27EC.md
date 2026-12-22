---
schema: 1
id: TSK-01MA4RNS4ZNEGJMSFY81QX27EC
kind: task
title: MCP tasking_find_similar
priority: 300
parent: STO-01MA4RJV4GEN2V74FHGMGBVMJB
result: 'Реализовано в коммите 3fa2648. Typed read tool tasking_find_similar (internal/mcpserver/similar_tools.go): обязательный id, опциональные kinds/ancestor_id/min_score/limit/include_done/include_deleted. Output: source (EntityView), candidates с полными EntityView (без Markdown), score, reasons (6 factors: name/weight/score/terms/distinctive_terms), already_related и стабильный порядок (детерминированная сортировка query.SimilarCandidates); отдельный блок defaults с применёнными значениями. Валидация: неизвестный ID → not_found с entity_id, epic/story источник → invalid_argument с entity_id, неверные kinds/limit/min_score → invalid_argument; stdout остаётся JSON-RPC (ошибки через классификатор addTool). В query добавлен экспорт EffectiveSimilarOptions (defaults: limit 10, min_score 0, kinds task/subtask/bug, includes false; клампы) — SimilarCandidates теперь использует его же, устранено расхождение между применёнными иreported defaults. Тесты: query TestEffectiveSimilarOptions; protocol similar_tools_test.go — успешный вызов (порядок mirror→host→bug, reasons, already_related, стабильность JSON между вызовами), фильтры min_score/limit/kinds с проверкой defaults, ошибки unknown/not_found/epic/story/invalid фильтры; tool включён в TestReadOnlyTools schema-check. gofmt, go test ./..., race (query/mcpserver/service), vet, build и coverage 83.5% проходят.'
created_at: 2026-12-18T14:25:10.815116424Z
updated_at: 2026-12-22T07:25:03.265625966Z
completed_at: 2026-12-22T07:25:03.265625966Z
reopened_at: null
deleted_at: null
---

Зарегистрировать typed tool с обязательным `id` и фильтрами FindSimilar. Output содержит source entity, candidates с полными краткими entity summary, score, reasons, already_related и стабильный порядок; отдельно возвращать применённые defaults. Неизвестный ID и epic/story дают структурированные ошибки, stdout остаётся JSON-RPC.
