---
schema: 1
id: TSK-01MAVE4EXKCN0BHMG9ZPQZRF7A
kind: task
title: Справочник hook-точек в TUI
priority: 30
parent: STO-01MARJ6ZJZ4GWB84NS6JBMH5NC
depends_on:
    - TSK-01MAVE4EHJPKRDFW78R6EJS89A
result: 'Справочник TUI объединяет primitives и hook-точки из общего HostReference с фильтрацией по имени, сигнатуре, описанию и примеру. Для hook-точки отображаются сигнатура, описание вызова/ошибок, permitted results, Mode replace и активный origin layer/file:line из LogicDefinitions с учётом overlay. Добавлены registry/filter и SimulationScreen-тесты с project override, обновлены docs и все 9 локалей через localetl (validate OK). Коммит ddcd4a5 (`feat(tui): document hook contracts and origins`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T09:43:29.459796096Z
updated_at: 2026-12-27T21:15:21.939811731Z
completed_at: 2026-12-27T21:15:21.939811731Z
reopened_at: null
deleted_at: null
---

Справочник hook-точек: когда вызывается, аргументы, ожидаемый результат и контракт ошибок, режим точки (hook поверх базового правила или замена целиком), слой, из которого берётся текущее определение. Часть истории STO-01MARJ6ZJZ4GWB84NS6JBMH5NC.
