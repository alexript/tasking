---
schema: 1
id: SUB-01MAP6WXYN6ZD2QJKQ50546H6D
kind: subtask
title: Декомпозиция parseFlags в internal/cli/main.go
priority: 160
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'parseFlags разбит на: структуру cliFlags (все указатели флагов), newCLIFlags (регистрация всех флагов), parseCLICommand (двухфазный парсинг: флаги до команды и аргументы после, дефолт tui, проверки unknown_command/command_arguments, ErrHelp не фатален), cliConfigOverrides (сборка map[string]any только из установленных Visit-флагами флагов). Поведение обработки ошибок и порядок проверок сохранены. Проверки: gofmt, go test ./..., go vet ./..., go build . — пройдены; смоук-тест `go run . version`, `--help`, unknown command — работают. Коммит: 5948249.'
created_at: 2026-12-25T09:00:50.517115192Z
updated_at: 2026-12-26T22:31:13.681068337Z
completed_at: 2026-12-26T22:31:13.681068337Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить parseFlags (89 строк, internal/cli/main.go:160) на осмысленные подфункции (по группам флагов) с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
