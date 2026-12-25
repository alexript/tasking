---
schema: 1
id: SUB-01MAP6WSSBEY2F9WDGTMXMW032
kind: subtask
title: Декомпозиция decomposeTaskTool в internal/mcpserver/decompose_tools.go
priority: 30
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'decomposeTaskTool (159 строк) разбит на: reloadDecomposePlan (Reload + PlanDecomposition + проверка fingerprint и источника драфтов), decomposeBatchContext (source, batch-parent, PriorityMetrics), buildDecomposeDrafts (пакетный тип decomposeDraftSource + сборка service-драфтов с маркерами), decomposeChildren/matchDecomposeMarker (сортированные активные дети и поиск по маркеру), previewDecomposeDrafts (превью no_op/conflict/create + проекция Impact), applyDecomposeBatch (создание батча, reconciliation NoOps, обновлённые Source/Parent). Поведение сохранено: projected parent state вычисляется из EntityState на пре-apply снапшоте (эквивалент прежнего output.Parent.State). Проверки: gofmt, go vet, go build, go test ./internal/mcpserver/ — ок; полный прогон — в конце пачки. Коммит 5e9dc65.'
created_at: 2026-12-25T09:00:46.251085079Z
updated_at: 2026-12-25T10:02:00.275667476Z
completed_at: 2026-12-25T10:02:00.275667476Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить decomposeTaskTool (159 строк, internal/mcpserver/decompose_tools.go:72) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
