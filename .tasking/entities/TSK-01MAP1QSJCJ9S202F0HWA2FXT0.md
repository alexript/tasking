---
schema: 1
id: TSK-01MAP1QSJCJ9S202F0HWA2FXT0
kind: task
title: Константы вместо разбросанных литералов путей (.tasking, config.yaml)
priority: 50
parent: STO-01MAP1NXYCRJQR52F5H8DKVN56
created_at: 2026-12-25T07:30:39.308506299Z
updated_at: 2026-12-25T07:30:39.308506299Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема

Литерал ".tasking" встречается 126 раз, "config.yaml" — 66 раз по всем Go-файлам (production и тесты). Часть вхождений, вероятно, уже покрыта константами пакетов, но значительная часть разбросана по internal/cli, internal/mcpserver, internal/storage, тестам. Это мешает безопасному переименованию структуры каталогов и провоцирует ошибки.

## Что сделать

- Найти существующие константы путей (internal/storage, internal/config) и расширить их до единого набора: ProjectDirName, EntitiesDirName, ConfigFileName и т.д.
- Заменить литералы на константы во всех пакетах, включая тесты.
- Не менять фактические пути на диске.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .
