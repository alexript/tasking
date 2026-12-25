---
schema: 1
id: TSK-01MAP1RGEJ6CS9K5FFQF81KM8H
kind: task
title: Общий helper вызова MCP tools в тестах
priority: 40
parent: STO-01MAP1NY8WAV678BNGZP5DBJSE
created_at: 2026-12-25T07:31:02.738361233Z
updated_at: 2026-12-25T07:31:02.738361233Z
completed_at: null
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
