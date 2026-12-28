---
schema: 1
id: TSK-01MAVE690V4NGEG4H6XFSAV7A9
kind: task
title: Восстановление буферов после перезапуска и тесты
priority: 40
parent: STO-01MARJC8Q65HGVTEPPNSEB1RRP
depends_on:
    - TSK-01MAVE68DM3QEHT4K0WABFGM1D
created_at: 2026-12-27T09:44:28.955640898Z
updated_at: 2026-12-28T07:10:05.392290284Z
completed_at: 2026-12-28T07:10:05.392290284Z
reopened_at: null
deleted_at: null
---

Набор открытых буферов и положения курсора восстанавливаются после перезапуска из XDG state; запись состояния не попадает в проектный каталог. Тесты через tcell.SimulationScreen и race-тесты проходят; стандартные проверки проходят. Критерий готовности истории STO-01MARJC8Q65HGVTEPPNSEB1RRP.
