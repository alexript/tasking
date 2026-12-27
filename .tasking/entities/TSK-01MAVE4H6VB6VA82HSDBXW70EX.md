---
schema: 1
id: TSK-01MAVE4H6VB6VA82HSDBXW70EX
kind: task
title: MCP-инструменты validate и reload логики
priority: 20
parent: STO-01MARJ78TSHVEAZ6SEZBH882N2
depends_on:
    - TSK-01MAVE4GRZ0FK4J5MKG1DAA0ZK
result: 'Добавлены MCP tasking_logic_validate и tasking_logic_reload с типизированными входными/выходными схемами. Service.ValidateLogicSource читает файл через общий сервис и загружает его в изолированный интерпретатор с configured limits, возвращая valid и LoadIssue без изменения активного engine/journal. Reload использует Service.ReloadLogic и возвращает diagnostics, layers, hooks_before/hooks_after; редактирования через MCP нет. Реальный protocol-тест подтверждает ошибки валидации, изоляцию журнала и применение внешней правки после reload; обновлена docs/mcp-server.md. Коммит e643142 (`feat(mcp): validate and reload logic sources`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T09:43:31.803198808Z
updated_at: 2026-12-27T20:51:55.694100792Z
completed_at: 2026-12-27T20:51:55.694100792Z
reopened_at: null
deleted_at: null
---

MCP-инструменты validate и reload: валидация файла парсером выбранного интерпретатора и перезагрузка слоёв через общий application service. Изменяющая операция одна — перезагрузка; правка файлов выполняется вне Tasking или в редакторе TUI. Часть истории STO-01MARJ78TSHVEAZ6SEZBH882N2.
