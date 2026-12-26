---
schema: 1
id: TSK-01MAP1QSJCJ9S202F0HWA2FXT0
kind: task
title: Константы вместо разбросанных литералов путей (.tasking, config.yaml)
priority: 50
parent: STO-01MAP1NXYCRJQR52F5H8DKVN56
result: 'Сделано в коммите 7cf3f11 (72 файла). Новый internal/storage/paths.go — единый набор констант макета: ProjectDirName (.tasking), EntitiesDirName, DocumentsDirName, RegressionsDirName, PlansDirName, RunsDirName, UXDirName, PersonasDirName, ScenariosDirName, BaselinesDirName, ConfigFileName. Заменены все точные литералы ".tasking" (132) и "config.yaml" (66) в production и тестах — конструкции filepath.Join, сравнения Base/Dir в watch.go/root.go, склейки через PathSeparator, const projectDataDir в mcpserver; составные префиксы в internal/ux/resource.go собраны из констант (ArchiveRoot, projectUXPrefix и др.). Фактические пути на диске не менялись. Проверки: gofmt, go vet, go build, go test ./... — зелёные; go test -race ./internal/tui и повторный полный -race прогон — чисто. При первом полном race-прогоне единожды сработал flaky-детектор гонки в tview SetRect/Flex.Draw (латентная, к рефакторингу отношения не имеет) — оформлена багом BUG-01MASVS2JWQDFS8GFDB7289V8N.'
created_at: 2026-12-25T07:30:39.308506299Z
updated_at: 2026-12-26T19:03:43.509512658Z
completed_at: 2026-12-26T19:03:43.509512658Z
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
