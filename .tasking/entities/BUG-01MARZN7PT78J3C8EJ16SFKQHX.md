---
schema: 1
id: BUG-01MARZN7PT78J3C8EJ16SFKQHX
kind: bug
title: tasking_ux_replay/save_baseline не предупреждают об устаревшем MCP-сервере; baseline, записанный через stale-сервер, фиксирует недетерминированное поведение
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Исправлено коммитом a17771b.

    ## Что сделано

    1. **tasking_ux_replay**: в UXReplayOutput добавлены поля `server_stale` и `warning` — при устаревшем бинарнике ответ явно несёт hint с коммитами (сборка vs HEAD).
    2. **tasking_ux_save_baseline**: новый входной флаг `allow_stale_server`. При server_stale без флага запись отклоняется ошибкой invalid_argument с текстом hint и указанием пересобрать/перезапустить сервер или передать флаг; с флагом baseline пишется, а вывод несёт server_stale/warning для аудита.
    3. **AGENTS.md** (раздел UX baselines): зафиксирована рутина — перед массовым обновлением baselines проверять tasking_server_info; при server_stale пересобрать (go install .) и перезапустить MCP-сервер; описаны warning-поле и защитный флаг.

    ## Проверки

    - Новые тесты internal/mcpserver/ux_stale_server_test.go: save_baseline отклоняет stale-запись без флага (файл baseline не создаётся, сообщение содержит путь обхода) и пишет с allow_stale_server=true; replay на stale-сервере возвращает server_stale=true и warning. Сетап через реальный git-репозиторий во временном проекте и подмену buildinfo.Commit (тот же шов, что в server_info_test).
    - go build ., go vet ./..., go test ./internal/mcpserver/ ./internal/ux/ ./internal/tui/ — зелёно; существующие тесты инструментов не пострадали (во временных root нет git → stale не определяется).
created_at: 2026-12-26T10:52:01.626519949Z
updated_at: 2026-12-26T12:22:26.167175231Z
completed_at: 2026-12-26T12:22:26.167175231Z
reopened_at: null
deleted_at: null
---

## Что происходило

При обновлении UX baselines после рестайлинга форм (SUB-01MAPWP73QNWNBDGC40P1ZQWK2) сессия работала через MCP-сервер, запущенный из устаревшего бинарника (server_stale=true по tasking_server_info: сервер собран с коммита 25920e6, HEAD уже содержал 0959baa с фиксом детерминизма ULID). Реплеи на stale-сервере по-прежнему давали случайный порядок сиблингов: compare метрики deadlocks и наборы достигнутых критериев колебались между прогонами (dependencies-edit в одном прогоне достигал goal, в другом — нет), а tasking_ux_save_baseline без предупреждения сохранил бы такой недетерминированный отчёт как baseline, отравив регрессионный детектор ложными диффами после перезапуска сервера.

## Точное наблюдение

- tasking_server_info корректно определяет server_stale и пишет hint про пересборку, но только его явно вызывают; tasking_ux_replay и tasking_ux_save_baseline не проверяют устарелость и не предупреждают.
- Агент не может сам перезапустить MCP-сервер (процесс порождён редактором); обход — отдельная утилита поверх тех же пакетов (cmd-прототип), что нарушает принцип «операции через одни интерфейсы».

## Влияние

Baseline, записанный через stale-сервер, фиксирует случайное поведение; после обновления сервера свежие реплеи (детерминированные) дают по нему постоянные ложные диффы — регрессионный детектор UX baselines шумит, доверие к compare падает. Агент вынужден либо просить пользователя перезапустить сервер, либо обходить MCP.

## Предложение

1. tasking_ux_replay/tasking_ux_save_baseline при server_stale добавляют в результат явное предупреждение (warning-поле), а save_baseline при наличии предупреждения требует подтверждающий флаг (например allow_stale_server: true) — по аналогии с expected-version защитой записи.
2. Документировать в AGENTS.md (раздел UX baselines): перед массовым обновлением baselines проверять tasking_server_info; при stale — пересобрать (go install .) и перезапустить MCP-сервер.
