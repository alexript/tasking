---
schema: 1
id: TSK-01MAVE68DM3QEHT4K0WABFGM1D
kind: task
title: Сохранение буферов и защита от внешних изменений
priority: 30
parent: STO-01MARJC8Q65HGVTEPPNSEB1RRP
depends_on:
    - TSK-01MAVE67ZTFPP6HK6GZYV6P18V
created_at: 2026-12-27T09:44:28.340841328Z
updated_at: 2026-12-28T06:42:11.262093264Z
completed_at: 2026-12-28T06:42:11.262093264Z
reopened_at: null
deleted_at: null
---

Сохранение отдельно выбранного буфера и всех изменённых одним действием; подтверждение потери правок при закрытии; dirty state по образцу редактора личного слоя. Внешние изменения: если файл на диске изменился после открытия, буфер предлагает перечитать или сохранить поверх, не затирая внешнюю правку молча. Часть истории STO-01MARJC8Q65HGVTEPPNSEB1RRP.
