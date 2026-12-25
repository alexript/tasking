---
schema: 1
id: TSK-01MAP21N6RZ5XPETTMCYCFN696
kind: task
title: Дополнить описание tasking_create правилами иерархии и примером
priority: 50
parent: STO-01MAP20XTPQBSMFQBMN6HRW4TH
created_at: 2026-12-25T07:36:02.520374658Z
updated_at: 2026-12-25T07:36:02.520374658Z
completed_at: null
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
