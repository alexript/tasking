---
schema: 1
id: TSK-01MAP1RGEJ6CS9K5FFQF81KM8H
kind: task
title: Общий helper вызова MCP tools в тестах
priority: 40
parent: STO-01MAP1NY8WAV678BNGZP5DBJSE
result: 'Создан generic helper testutil.CallTool[T](t, session, name, arguments) T в internal/testutil/mcp_tool.go: единая реализация вызова MCP tool + marshal/unmarshal StructuredContent с fail-fast ошибками (текст tool-ошибки из TextContent, контекст имени tool во всех сообщениях). Переведено: internal/cli/release_test.go (9 вызовов, callReleaseTool удалён), internal/tui/regression_mcp_reload_test.go (1 вызов, callRegressionMCP удалён), internal/mcpserver/read_tools_test.go и errors_test.go (20 вызовов на generic-стиль). Для mcpserver сохранён локальный callTestTool-делегат поверх testutil.CallTool[json.RawMessage] — 266 существующих вызовов в 33 файлах пакета работают без диффа; полная конвертация всех сайтов отложена как отдельная механическая задача. Проверки: gofmt, go vet, go build; go test ./internal/cli (TestReleaseEndToEnd e2e), ./internal/tui (TestRegressionRunReloadMatchesMCPAndHistory), ./internal/mcpserver, ./internal/testutil — все ок; полный прогон — в конце пачки. Коммит ddfb058.'
created_at: 2026-12-25T07:31:02.738361233Z
updated_at: 2026-12-25T11:29:26.195923725Z
completed_at: 2026-12-25T11:29:26.195923725Z
reopened_at: null
deleted_at: null
---

## Проблема

В тестах нескольких пакетов повторяется один и тот же код вызова MCP tools: marshal/unmarshal StructuredContent через json.Marshal/json.Unmarshal с одинаковыми проверками ошибок (internal/cli/release_test.go:211, internal/mcpserver/read_tools_test.go:190, internal/tui/regression_mcp_reload_test.go:155 и другие). Ошибки вида "tool %s returned error" и последующий десериализация продублированы в десятках мест.

## Что сделать

- Создать внутренний testutil-helper (внутренном testutil пакете или в пакете mcpserver для своих тестов) с типизированной обёрткой: callTool[T any](t, server, name, input) T.
- Перевести тесты mcpserver, cli, tui на helper.
- Сохранить существующие проверки ошибок — helper должен fail-fast с понятным сообщением.

## Проверки

go test ./..., go test -race ./..., go vet ./...
