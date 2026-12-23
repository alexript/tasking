---
schema: 1
id: SUB-01MAHA7WW3H4QXXYZ3189NXPZM
kind: subtask
title: Сохранение ввода при внешних событиях плана
priority: 520
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
depends_on:
    - SUB-01MAHA7WW3T4R4TR6AEZGTGE18
    - SUB-01MAHA7WW39NQDTANT0BRGZM2E
created_at: 2026-12-23T11:23:03.427202906Z
updated_at: 2026-12-23T11:23:03.427202906Z
completed_at: null
reopened_at: null
deleted_at: null
---

При внешнем изменении редактируемого плана (watcher-событие плана/MCP) форма не перезагружает поля и показывает предупреждение; сохранение с устаревшей версией даёт понятный конфликт с выбором: перечитать план (с подтверждением потери ввода) или продолжить редактирование. Тесты SimulationScreen.

<!-- tasking-decompose:fingerprint=48870e834299553075ac5e1788f13eab0337d46319f276ecc71bc81318827f61:index=2 -->
