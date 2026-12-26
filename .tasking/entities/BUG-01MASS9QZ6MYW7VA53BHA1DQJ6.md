---
schema: 1
id: BUG-01MASS9QZ6MYW7VA53BHA1DQJ6
kind: bug
title: UX MCP-сервер помечает себя server_stale после собственных авто-коммитов данных
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено в коммите 0342f84. serverInfo (internal/mcpserver/server_info.go) больше не сравнивает голые хэши: при расхождении ServerCommit и HEAD вычисляется diff деревьев git между двумя коммитами (go-git object.DiffTree), и сервер помечается stale только если изменения есть вне каталога .tasking/ (сущности, конфигурация, UX-ресурсы — data-only коммиты сервера игнорируются). Если коммит сборки не резолвится в репозитории — прежнее поведение (hash comparison). Description инструмента tasking_server_info уточнено. Тесты: новый TestServerInfoIgnoresDataOnlyCommits (data-only коммит → не stale, code-коммит → stale), TestServerInfoFlagsStaleBinary зелёный (включая fallback на нерезолвящийся коммит). Проверки: gofmt, go vet, go build, go test ./..., go test -race ./internal/mcpserver ./internal/ux — все зелёные. Важно: эффект применится после пересборки и перезапуска MCP-сервера — текущий процесс продолжает отдавать старую логику до рестарта.'
created_at: 2026-12-26T18:20:08.038406916Z
updated_at: 2026-12-26T18:29:45.644600705Z
completed_at: 2026-12-26T18:29:45.644600705Z
reopened_at: null
deleted_at: null
---

## Проблема (обнаружено при записи baseline ready-work-ranking, 2026-12-26)

MCP-сервер tasking при изменении сущностей сам делает git-коммиты («tasking: create bug …», «tasking: complete …»). Эти коммиты двигают project HEAD, тогда как работающий сервер помнит лишь commit своей сборки. В результате `tasking_server_info` сразу начинает возвращать `server_stale: true` без единого изменения кода, а `tasking_ux_replay` добавляет warning, а `tasking_ux_save_baseline` отклоняет запись без `allow_stale_server=true`.

## Воспроизведение

1. Запустить MCP-сервер из чистого дерева (server_stale=false).
2. Через MCP создать или завершить любую сущность — сервер сам коммитит изменение .tasking.
3. `tasking_server_info` → server_stale=true; `tasking_ux_save_baseline` требует allow_stale_server=true.

## Влияние

Любая сессия UX-исследования с созданием багов (штатный цикл обратной связи по AGENTS.md) заканчивается «устаревшим» сервером, и запись baselines требует обходного флага. Предупреждение перестаёт отличать реальный кодовый дрейф от собственных data-коммитов сервера.

## Возможные направления исправления

- Не учитывать коммиты, сделанные самим сервером (запоминать собственный HEAD после каждого авто-коммита), либо
- не двигать проверяемый ref авто-коммитами данных, либо
- помечать такую «устарелость» отдельным флагом/data_stale вместо server_stale.
