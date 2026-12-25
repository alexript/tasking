---
schema: 1
id: BUG-01MAP8XE33GWDN7XTTT7EFXVPW
kind: bug
title: 'Флаки TestUXAgentFixturePermissionsUseExplicitDecisions: зависание модалки permission под полным прогоном'
priority: 10
parent: TSK-01MAP5GD9AQYP7NE89X6SZNQBH
created_at: 2026-12-25T09:36:04.195813174Z
updated_at: 2026-12-25T09:36:04.195813174Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема

Тест TestUXAgentFixturePermissionsUseExplicitDecisions (internal/tui, ux_app_test.go:480) завис на 9m48s при полном параллельном прогоне go test ./... (2026-12-25, ~12:23) и был убит общим таймаутом 10m0s. Стек: главный тест-горутин заблокирован на `<-done` (ux_app_test.go:526), горутина Prompt заблокирована в authorizeAgent на select ожидания decision (internal/tui/agent.go:426) — решение модалки permission после Enter не дошло до канала. Повторный фоновый прогон того же состава дал FAIL пакета tui за 62s (детали не зафиксированы).

## Что было attempted

1. Изолированный прогон go test ./internal/tui/ -run TestUXAgentFixturePermissionsUseExplicitDecisions -count=1 — проходит за 0.02s.
2. Полный пакет go test ./internal/tui/ -count=1 — проходит за 19s.
3. Зависание воспроизвелось только под полным go test ./... с параллельными пакетами (высокая загрузка CPU).

## Влияние

Ложные зависания полного прогона блокируют проверку изменений (единый таймаут 10m убивает весь бинарный прогон пакета tui).

## Направление исправления

Проверить доставку решения модалки: авторизация идёт через app.queueUpdate (в тесте синхронный), но Enter через modal.InputHandler() при заблокированном/перегруженном event loop может не дойти до DoneFunc; рассмотреть синхронную отправку решения из SetDoneFunc, запасной таймаут в тесте или -timeout детектирование.
