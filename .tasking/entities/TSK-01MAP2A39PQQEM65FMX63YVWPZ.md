---
schema: 1
id: TSK-01MAP2A39PQQEM65FMX63YVWPZ
kind: task
title: Аудит и корректировка описаний остальных MCP-инструментов
priority: 50
parent: STO-01MAP20XTPQBSMFQBMN6HRW4TH
created_at: 2026-12-25T07:40:39.094571089Z
updated_at: 2026-12-25T07:40:39.094571089Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема

Ревизия всех MCP-инструментов Tasking (2026-12-25) выявила системный паттерн: самые важные неочевидные доменные правила не описаны в метаданных инструментов и обнаруживаются агентом только по ошибке в рантайме. Содержательные описания есть у `tasking_create`, `tasking_move`, `tasking_adjust_priorities`, `tasking_decompose_task`, `tasking_link_related`/`unlink` и регрессионных/UX-инструментов; остальные описаны одной фразой.

## Единый принцип исправления

В description попадает всё, что иначе агент узнает только из кода ошибки: каскады, запрещённые комбинации, CAS-семантика, идемпотентность. Одно предложение на поведение; очень длинные тексты нежелательны — они расходуют контекст агента. Поведение инструментов и коды ошибок не меняются, только метаданные discovery.

## Конкретные пробелы (проверено по коду)

| Инструмент | Что дописать | Код правила |
|---|---|---|
| tasking_set_dependencies | Зависимости запрещены для epic/story; нельзя зависеть от себя; ограничения на типы зависимостей; детект циклов | internal/domain/dependencies.go:23-49 |
| tasking_reopen | Reopen каскадно поднимается вверх по цепочке предков — переоткрываются завершённые task/story/epic | internal/domain/status.go:178-212 |
| tasking_delete | Удаление скрывает всё поддерево (IsHidden); под удалённым родителем запрещены complete/move/create | internal/domain/status.go:152, internal/domain/entity.go:239-251 |
| tasking_restore | Восстановление не каскадит вверх — удалённые предки остаются удалёнными | internal/domain/lifecycle.go:15 |
| tasking_complete | Дополнительные отказы: удалённый предок (hidden), заблокированные зависимости, невалидный result | internal/domain/status.go:152-176 |
| tasking_move | Нельзя перенести под done/удалённого родителя; у эпика не может быть родителя (частично уже в hierarchyRule) | internal/domain/entity.go:230-251 |
| tasking_update | Семантика expected_version (оптимистичный CAS, конфликт при устаревшей версии); nil-поля не меняются; title не может быть пустым | internal/service/service.go:292 |

## Что сделать

- Дописать недостающие правила в Description перечисленных инструментов; заодно проверить read-инструменты (tasking_search, tasking_get, tasking_tree, tasking_ready, tasking_pick_work, tasking_find_*) на соответствие тому же принципу.
- После правок сверить каждый код ошибки домена (ErrInvalidDependency, ErrDependencyCycle, ErrEntityBlocked, ErrNotManuallyCompletable, version conflict) с тем, что описан в инструменте, который его может вернуть.
- Учесть результаты задачи TSK-01MAP21N6RZ5XPETTMCYCFN696 (tasking_create) — не дублировать и согласовать формулировки.

## Проверки

gofmt, go vet ./..., go build ., go test ./... (особенно тесты mcpserver, проверяющие описания/схемы). Ручная проверка через MCP list-tools: каждый изменённый description читаем и содержит правила.
