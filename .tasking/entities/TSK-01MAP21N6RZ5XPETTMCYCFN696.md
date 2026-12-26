---
schema: 1
id: TSK-01MAP21N6RZ5XPETTMCYCFN696
kind: task
title: Дополнить описание tasking_create правилами иерархии и примером
priority: 50
parent: STO-01MAP20XTPQBSMFQBMN6HRW4TH
result: 'Сделано в коммите 191b8be. Описания инструментов (только метаданные tool discovery, поведение и коды ошибок не менялись): tasking_create — добавлен явный список допустимых комбинаций kind→parent (epic без родителя; story→epic; task→story; subtask→task; bug→task), пояснение что задача под эпиком требует промежуточной story (прямой task→epic отклоняется invalid_parent) и пример последовательности из трёх вызовов epic → story → task; tasking_move — правило активности целевого родителя (completed/hidden отклоняются); tasking_complete — требование непустого result для subtask/bug и запрет при активных детях; tasking_reopen — каскадное переоткрытие завершённых предков. Правила сверены с доменом (internal/domain/entity.go ValidateParent/ValidateParentForCreation, status.go ValidateCompletionResult, Reopen). Тест TestWriteToolsEndToEnd расширен проверками новых описаний через list-tools свежего тестового сервера. Проверки: gofmt, go vet, go build, go test mcpserver/service/domain — зелёные. Новые описания начнут отдаваться после пересборки и перезапуска MCP-сервера (текущий процесс держит старый бинарник).'
created_at: 2026-12-25T07:36:02.520374658Z
updated_at: 2026-12-26T19:21:22.080430175Z
completed_at: 2026-12-26T19:21:22.080430175Z
reopened_at: null
deleted_at: null
---

## Проблема (обратная связь от агента, 2026-12-25)

Описание MCP-инструмента `tasking_create` содержит фразу «Hierarchy: epic has no parent, story requires an epic parent, task requires a story parent», но при попытке создать `task` с parent-эпиком агент получил ошибку `invalid_parent` только после реального вызова. Из описания неочевидны практические следствия:

- агент, которому нужно «добавить задачу в эпик», не понимает, что прямой вызов `kind=task` с parent epic будет отклонён и требуется промежуточная story;
- не указано, что создание subtask/bug в completed task автоматически переоткрывает родителей, а creation под completed/hidden parent отклоняется;
- нет примера правильной последовательности вызовов (epic → story → task).

## Что сделать

- Расширить description инструмента `tasking_create`: явно перечислить допустимые kind→parent комбинации в виде таблицы или списка, включая особые случаи (completed parent, hidden parent, reopen-on-create).
- Добавить в description краткий пример типичной последовательности создания иерархии.
- Проверить и при необходимости аналогично уточнить описания `tasking_move`, `tasking_complete`, `tasking_reopen`, если их ограничения также выявляются только ошибкой в рантайме.
- Не менять поведение инструментов и коды ошибок — только метаданные, отдаваемые при tool discovery.

## Проверки

- gofmt, go vet ./..., go build ., go test ./... (особенно тесты mcpserver на описания/схемы инструментов, если есть).
- Ручная проверка: описание `tasking_create`, полученное через MCP list-tools, содержит правила иерархии и пример.
