---
schema: 1
id: TSK-01MAVE4DKZP0DZF9MW7ZZ5105S
kind: task
title: Детерминизм diff'а, пустые слои и тесты
priority: 30
parent: STO-01MARJ6Z7P6VW5A3D3K86WA4PV
depends_on:
    - TSK-01MAVE4CZZE0XE5FSFTYVMN83S
created_at: 2026-12-27T09:43:28.127065017Z
updated_at: 2026-12-27T09:46:02.625434291Z
completed_at: null
reopened_at: null
deleted_at: null
---

Детерминированный порядок списков и стабильный формат diff'а; данные через общий application service. Понятное поведение при пустых слоях и отсутствии переопределений (пустой список без пугающих сообщений). Тесты через tcell.SimulationScreen; стандартные проверки проходят. Критерий готовности истории STO-01MARJ6Z7P6VW5A3D3K86WA4PV.
