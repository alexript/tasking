---
schema: 1
id: BUG-01MARWMGNB08MTEZ423V5AHD7V
kind: bug
title: 'UX replay/compare: метрика deadlocks нестабильна между прогонами одного action-лога и даёт шумные диффы'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: |-
    Исправлено коммитом 0959baa.

    Причина нестабильности: порядок сиблингов в дереве сортировался по (priority, ID), а ID сущностей фикстуры — случайные ULID (random entropy), причём все сущности создаются в одну миллисекунду. Каждая UX-сессия получала случайный порядок детей, реплей одного action-лога ходил по разным деревьям, и метрика deadlocks прыгала между прогонами (воспроизведено тестом: 6 vs 0 на логе move-entity из 48 шагов; compare по находкам при этом чистый).

    Исправление: domain.NewID теперь использует процессный монотонный источник энтропии (ulid.Monotonic через LockedMonotonicReader) — ULID строго возрастают в пределах одной миллисекунды, ID-упорядоченные представления следуют порядку создания. Поведение продукта не изменилось, улучшена и детерминированность реального приложения для сущностей, созданных в одну миллисекунду.

    Проверки: новый тест TestUXReplayIsDeterministicAcrossRuns (internal/tui) дважды прогоняет записанный лог baseline move-entity через реальный TUI-драйвер и сравнивает пошаговые change paths и метрики отчётов — 10 повторов без расхождений; deadlocks=0 в обоих прогонах. Юнит-тест TestNewIDIsMonotonicWithinOneMillisecond в internal/domain. gofmt, go vet, go build, go test ./... — зелёно; go test -race чист для затронутых пакетов (domain, ux, service, mcpserver, tui кроме пресуществующей гонки BUG-01MAQ7F97ESREEPTJA8EWE0CN1).
created_at: 2026-12-26T09:59:12.299015587Z
updated_at: 2026-12-26T10:36:29.693290716Z
completed_at: 2026-12-26T10:36:29.693290716Z
reopened_at: null
deleted_at: null
---

## Что происходило

При обновлении UX baselines после рестайлинга форм (SUB-01MAPWP73QNWNBDGC40P1ZQWK2) прогнан tasking_ux_replay для baseline move-entity (исходный отчёт RPT-01MAQ6209FJ8NME7Y3AM52VBQD, новый RPT-01MARW6Y1AKPKYD4KP6Q46QNJR) и затем tasking_ux_compare.

## Точное наблюдение

- Compare по находкам чистый: new=[], regressed=[], fixed=[] — поведение не изменилось.
- При этом метрический дифф: delta.deadlocks = 6 (в baseline 0, в свежем прогоне 6). Критерии сценария в обоих прогонах достигаются не полностью (goal_achieved=false в обоих), набор достигнутых/недостигнутых критериев между прогонами отличается (интерактивный сценарий с mouse-click шагами).
- В шагах нового прогона явных дедлок-событий не видно: все 48 действий переводят страницы ожидаемо (main ↔ entity-form), action-лог не помечен deadlocked.

## Влияние

Метрика deadlocks в compare даёт шумный дифф без находок: регрессионный детектор UX baselines будет сообщать о «дедлоках» на неизменном поведении, что затрудняет отличие реальных регрессий от нестабильности метрики. Аналогично +1 deadlock был наблюдён в find-and-edit-task (RPT-01MARW625G8V4SGTXX1RHEPEG7 против baseline) тоже без новых находок.

## Предложение

Проверить серверный подсчёт deadlocks в UX-сессиях: зафиксировать, что именно инкрементирует счётчик (повтор цикла без изменения состояния? stop-condition «available controls cannot advance»?), сделать подсчёт детерминированным между прогонами одного action-лога или перенести deadlock-индикацию в явные находки с fingerprint, чтобы compare мог отличать реальный дедлок от шума.
