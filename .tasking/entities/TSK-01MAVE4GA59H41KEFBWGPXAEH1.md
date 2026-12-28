---
schema: 1
id: TSK-01MAVE4GA59H41KEFBWGPXAEH1
kind: task
title: Экран поиска по исходникам и тесты
priority: 30
parent: STO-01MARJ6ZVV3N3W93GP5PESTDFH
depends_on:
    - TSK-01MAVE4FYPCTPX6S0YA97WMB6E
result: 'Экран поиска исходников подтверждён тестами: поиск по тексту и именам defn/defmac/hook-точек, переходы viewer/editor, пустой результат, Ctrl+D definitions mode. Добавлена SimulationScreen-проверка размеров 120×40/80×24, локализованных заголовков/empty/footer en-US и ru-RU и соответствия border color активной теме. Коммит 01bac62 (`test(tui): cover localized logic search rendering`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.5%.'
created_at: 2026-12-27T09:43:30.885249729Z
updated_at: 2026-12-28T00:36:13.939651237Z
completed_at: 2026-12-28T00:36:13.939651237Z
reopened_at: null
deleted_at: null
---

Экран поиска по образцу экрана поиска сущностей: согласование с темой и локализация (строки через localetl). Тесты через tcell.SimulationScreen покрывают поиск, переходы и пустые результаты; стандартные test/race/vet/build/coverage проходят. Критерий готовности истории STO-01MARJ6ZVV3N3W93GP5PESTDFH.
