---
schema: 1
id: SUB-01MAXM5WZMY7AAWQ76HE5GZ80J
kind: subtask
title: Реализовать сохранение всех dirty-буферов одним действием
priority: 40
parent: TSK-01MAVE68DM3QEHT4K0WABFGM1D
created_at: 2026-12-28T06:07:36.948829265Z
updated_at: 2026-12-28T06:07:36.948829265Z
completed_at: null
reopened_at: null
deleted_at: null
---

Добавить Save All в LogicSourcesScreen: текущий и остальные dirty buffers сохраняются через общий service с expected versions, чистые пропускаются, reload применяется один раз; добавить локализованную команду и SimulationScreen-тесты.

<!-- tasking-decompose:fingerprint=7f8b5f29b254c84a61d754b7219eeefa3a3b9e7e58d3e627c65d11e23cd8bcb1:index=0 -->
