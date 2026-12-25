---
schema: 1
id: BUG-01MAP8XE33GWDN7XTTT7EFXVPW
kind: bug
title: 'Флаки TestUXAgentFixturePermissionsUseExplicitDecisions: зависание модалки permission под полным прогоном'
priority: 10
parent: TSK-01MAP5GD9AQYP7NE89X6SZNQBH
created_at: 2026-12-25T09:36:04.195813174Z
updated_at: 2026-12-25T09:38:49.554574852Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема

Тест TestUXAgentFixturePermissionsUseExplicitDecisions (internal/tui, ux_app_test.go:480) недетерминирован под нагрузкой:

1. Зависание на 9m48s при полном параллельном go test ./... (2026-12-25 ~12:23), убит общим таймаутом 10m0s. Стек: тест-горутин на `<-done` (ux_app_test.go:526), горутина Prompt в authorizeAgent на select ожидания decision (internal/tui/agent.go:426) — решение модалки после Enter не дошло до канала.
2. go test -race ./internal/tui/ стабильно падает: 83 WARNING: DATA RACE, все внутри этого теста, гонки на agent.go:410 (DoneFunc modal) и agent.go:423 (Pages.AddAndSwitchToPage) между горутинами 414–417. Воспроизводится изолированно: go test -race -run TestUXAgentFixturePermissionsUseExplicitDecisions -count=3 ./internal/tui/ — 83 предупреждения и на чистом HEAD (до незакоммиченных изменений), и с ними — гонка пре-существующая, не вызвана последними рефакторингами.

## Что было attempted

1. Изолированный прогон без -race: -count=1 — проходит за 0.02s; полный пакет без -race — 19s ок.
2. Изолированный прогон с -race -count=3: 83 WARNING: DATA RACE стабильно.
3. Сравнение с чистым HEAD (git stash): те же 83 гонки — не регрессия.

## Влияние

Обязательный go test -race ./... даёт ложный FAIL пакета tui (63s) на каждом прогоне; зависание под полным прогоном убивает весь бинарный прогон 10-минутным таймаутом.

## Направление исправления

Прогнать модалку permission полностью через event loop / единый mutex: Pages-операции и отправка decision в DoneFunc идут из разных горутин без общей синхронизации с тестовым InputHandler; рассмотреть канал решений с единым владельцем, запасной таймаут в тесте и изоляцию modal Enter-доставки.
