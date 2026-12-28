---
schema: 1
id: TSK-01MAVE2W9AJVTH4552HJST679V
kind: task
title: Перезагрузка через общий сервис и интеграционные тесты
priority: 40
parent: STO-01MARJ6G9TBZZAPYH8RBYGHFZE
depends_on:
    - TSK-01MAVE2VZ1PYAGACWF5X07397Q
created_at: 2026-12-27T09:42:37.610601233Z
updated_at: 2026-12-28T03:12:34.587771414Z
completed_at: 2026-12-28T03:12:34.587771414Z
reopened_at: null
deleted_at: null
---

Перезагрузка маршрутизируется через общий application service и доступна MCP и CLI из того же сервиса. Тесты через tcell.SimulationScreen и race-тесты конкурентных перезагрузок проходят; стандартные проверки проходят. Критерий готовности истории STO-01MARJ6G9TBZZAPYH8RBYGHFZE.
