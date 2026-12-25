---
schema: 1
id: SUB-01MANK0G3GXCEGA5G15Y7SWZAJ
kind: subtask
title: Проверить product plan регрессионных планов
priority: 900
parent: TSK-01MA4VD0BGPMJ4QNGWRY1Y3F76
result: 'Product plan дополнен schema: 1 и точными полями RPL/RLC/RRN, Markdown body, strict decoding, UTC/canonical bytes и изоляцией regression indexes от entity readiness. Существующие разделы уже покрывают target rules, CRUD/service boundaries, expected_version, мягкое удаление, append-only runs, counts и overall outcomes. git diff --check прошёл. Коммит 4175b39.'
created_at: 2026-12-25T03:13:15.8885493Z
updated_at: 2026-12-25T03:13:56.1469499Z
completed_at: 2026-12-25T03:13:56.1469499Z
reopened_at: null
deleted_at: null
---

Дополнить plan недостающими деталями RPL/RLC/RRN, schema, outcomes и границами service/storage.

<!-- tasking-decompose:fingerprint=c7fe222bac2876ca1dbcc518dcc76037fee96b5bde54296cbfd8866767db2e9d:index=0 -->
