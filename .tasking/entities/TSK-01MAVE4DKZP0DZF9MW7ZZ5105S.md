---
schema: 1
id: TSK-01MAVE4DKZP0DZF9MW7ZZ5105S
kind: task
title: Детерминизм diff'а, пустые слои и тесты
priority: 30
parent: STO-01MARJ6Z7P6VW5A3D3K86WA4PV
depends_on:
    - TSK-01MAVE4CZZE0XE5FSFTYVMN83S
result: 'Детерминированный формат diff закреплён тестом reflect.DeepEqual двух одинаковых отчётов: Layers/Lines/Kinds/OldLine/NewLine стабильны. Пустые стороны уже покрыты: обе отсутствующие стороны дают Equal=true и пустой список без ошибки; отсутствующее определение аналогично. UI показывает спокойный placeholder no differences. Коммит c3de168 (`test(service): pin deterministic logic diffs`). Полные go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84.6%.'
created_at: 2026-12-27T09:43:28.127065017Z
updated_at: 2026-12-28T01:18:18.967141719Z
completed_at: 2026-12-28T01:18:18.967141719Z
reopened_at: null
deleted_at: null
---

Детерминированный порядок списков и стабильный формат diff'а; данные через общий application service. Понятное поведение при пустых слоях и отсутствии переопределений (пустой список без пугающих сообщений). Тесты через tcell.SimulationScreen; стандартные проверки проходят. Критерий готовности истории STO-01MARJ6Z7P6VW5A3D3K86WA4PV.
