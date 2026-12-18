---
schema: 1
id: TSK-01MA4T87KQ9T9E2XVMNP29X7RD
kind: task
title: Встроенные шаблоны сообщений
priority: 0
parent: STO-01MA4T5D7H8GXQX7X1J42B6XYP
result: 'В `internal/service/message.go` добавлены typed `MessageContext` (Operation/Kind/ID/Title/Paths/Count/ChangeSummary и ID-группы), `DefaultTemplate`, `RenderDefaultMessage` и структурированное body. ChangeSet получил optional primary `ChangeSubject` с kind/ID/title/entity_id и defensive clone. Реализованы defaults для create/update/move/complete/reopen/delete/restore, dependencies, document CRUD, project configuration и UX resources. Одиночная сущность использует `tasking: <operation> <kind> <ID> <title>`, batch — `tasking: <operation> <count> resources`; body содержит Operation, отсортированные entity/document/resource IDs, added/modified/removed summary и paths. Title/Kind/ID в subject нормализуются по whitespace, timestamps и configuration values в сообщение не включаются. Тесты покрывают все операции, document actions, batch ordering и counts, config без значений, UX, отсутствие timestamps и однострочный subject. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; покрытие 84.2%.'
created_at: 2026-12-18T14:52:44.023099678Z
updated_at: 2026-12-18T17:28:31.229652366Z
completed_at: 2026-12-18T17:28:31.229652366Z
deleted_at: null
---

Добавить читаемые defaults по операциям: `tasking: create task <ID> <title>`, update/move/complete/reopen/delete/restore, dependencies, document CRUD, config и UX resources; batch использует `tasking: <operation> <count> resources` со списком ID в теле. Сообщение содержит краткий subject и структурированное body с operation, IDs и paths, без timestamps в самом шаблоне и без секретов.
