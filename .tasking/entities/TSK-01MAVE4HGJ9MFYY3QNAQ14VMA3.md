---
schema: 1
id: TSK-01MAVE4HGJ9MFYY3QNAQ14VMA3
kind: task
title: Сквозной MCP-сценарий, тесты и документация
priority: 30
parent: STO-01MARJ78TSHVEAZ6SEZBH882N2
depends_on:
    - TSK-01MAVE4H6VB6VA82HSDBXW70EX
result: 'Добавлен TestLogicStdioWorkflowAndConcurrentReload: реальный stdio клиент выполняет read → внешняя правка → validate → reload → read/diagnostics, включая structured load issue и восстановление. Два независимых MCP-процесса затем выполняют 5 параллельных validate/reload циклов без ошибок. docs/mcp-server.md описывает ACP workflow. Коммит 9006a80 (`test(mcp): exercise logic workflow over stdio`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.5%.'
created_at: 2026-12-27T09:43:32.114468462Z
updated_at: 2026-12-28T00:45:16.01223759Z
completed_at: 2026-12-28T00:45:16.01223759Z
reopened_at: null
deleted_at: null
---

Сквозной сценарий для ACP-агента реальным stdio MCP-клиентом: прочитать слой → внести правку внешним редактором → валидировать → перезагрузить → получить диагностику. End-to-end и race-тесты; обновление главы docs по MCP tools; стандартные проверки проходят. Критерий готовности истории STO-01MARJ78TSHVEAZ6SEZBH882N2.
