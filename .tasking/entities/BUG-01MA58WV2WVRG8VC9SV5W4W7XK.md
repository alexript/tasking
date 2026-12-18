---
schema: 1
id: BUG-01MA58WV2WVRG8VC9SV5W4W7XK
kind: bug
title: Watcher применяет устаревший снимок после собственной записи MCP
priority: 0
parent: TSK-01MA58WSR735ZXMC5GBBGMTCJ7
result: Устаревшие события watcher больше не перезаписывают более новое состояние сущностей и документов. Добавлен регрессионный тест; release end-to-end прошёл восемь последовательных запусков.
created_at: 2026-12-18T19:08:39.3881636Z
updated_at: 2026-12-18T19:08:43.004655Z
completed_at: 2026-12-18T19:08:43.004655Z
deleted_at: null
---

## Проблема
После `tasking_update` сервис и Markdown уже содержали новые данные, но queued watcher event с более раннего состояния мог примениться позже. `Service.ApplyExternal` безусловно заменял текущую сущность этим снимком, и немедленный `tasking_get` intermittently возвращал прежние title, description и `updated_at`. Ошибка воспроизводилась примерно в одном из пяти release-прогонов.

## Исправление
В `internal/service/external.go` добавлена защита для сущностей и документов: событие с `updated_at` раньше текущей записи игнорируется. В `internal/service/service_test.go` добавлен регрессионный тест `TestServiceIgnoresStaleExternalSnapshots`, который подтверждает, что старый watcher-снимок не заменяет текущее название.

## Проверка
Пакет `internal/service` проходит. Сквозной `TestReleaseEndToEnd`, включающий update и немедленный get через реальный stdio MCP, успешно выполнен восемь раз подряд.
