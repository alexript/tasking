---
schema: 1
id: BUG-01MAQ7X3BYNF1BG6XM62GHVXFD
kind: bug
title: 'UX baselines зависят от локали MCP-сервера: replay/compare текстуально сравнивают локализованные строки, сценарий не задаёт локаль'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Реализовано фиксирование локали на уровне UX-сессии. internal/ux/session.go: SessionManager.Start резолвит локаль (параметр locale инструмента tasking_ux_start → поле locale сценария → канонический en-US), применяет l10n.SetLocale до создания драйвера и восстанавливает прежнюю локаль при finish/ошибках; unsupported-локаль отклоняется с invalid_argument. Локаль записывается в отчёт (Report.Locale, заголовок report.md), replay наследует локаль исходного отчёта (replay.go). MCP-инструмент tasking_ux_start получил опциональный параметр locale. Тесты: TestSessionManagerPinsAndRestoresLocale, TestSessionManagerLocaleResolutionAndValidation. Проверки: go test ./... и go vet ./... зелёные. Документация: docs/mcp-server.md (ux_start/ux_replay), правило канонической локали в AGENTS.md. Важно: работающий MCP-сервер — старый бинарник; обновление baselines в en-US станет возможно после его пересборки/перезапуска из master.'
created_at: 2026-12-25T18:37:39.070025102Z
updated_at: 2026-12-25T19:10:00.025024062Z
completed_at: 2026-12-25T19:10:00.025024062Z
reopened_at: null
deleted_at: null
---

## Что происходило

После фикса клавиатурного потока dependency editor (BUG-01MAPSYCY5GYWVP3HMNMFM4CSQ) потребовалось обновить baseline сценария dependencies-edit по правилу AGENTS.md «UX baselines». Реплей старого отчёта (RPT-01MAQ7S7K715RJMVEDVB3K22NH) прошёл в интерфейсе на русском, хотя исходный baseline RPT-01MAPR52Y522BYC026VVDT25D2 записан на английском.

## Точное наблюдение

1. Локаль UX-сессии наследуется от процесса MCP-сервера: config.Load → l10n.SetLocale выполняется один раз при старте сервера (internal/cli/main.go:71-100), сценарий/persona не задают локаль.
2. Критерии success_criteria сравнивают экранные строки текстуально: expected `blocked` против фактического `заблокирована` помечается achieved=false (видно в критериях blocked_state_visible/dependency_jump реплея).
3. Пользовательская конфигурация ~/.config/tasking/config.yaml содержит `locale: ru-RU`, поэтому любой replay/compare в текущем окружении идёт по-русски и даёт ложные расхождения против англоязычных baseline.

## Влияние

Обновление любого baseline зависит от локали оператора: запись под текущей локалью (ru-RU) отравит согласованность с остальными 8 англоязычными baseline и сломает будущие сравнения; без перезапуска MCP-сервера с другой локалью корректно обновить baseline невозможно. tasking_ux_compare превращается в источник ложных диффов.

## Предложение

- Задать локаль явно на уровне сценария или сессии (например, поле `locale` в scenario/persona или параметр tasking_ux_start), применять её через l10n.SetLocale на время сессии.
- Либо фиксировать локаль в манифесте baseline и отклонять/предупреждать при replay в иной локали.
- Дописать правило в AGENTS.md: baselines записываются в канонической локали (en-US).
