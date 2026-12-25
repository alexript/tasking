---
schema: 1
id: SUB-01MANH8VYVHNDF5RJR035TNA73
kind: subtask
title: Проверить product plan анализа приоритетов
priority: 900
parent: TSK-01MA4SA1S3YTDQSCWA1W1EFTAT
result: 'Product plan дополнен контрактом AnalyzePriorities: id/ancestor/project scope, observations, все kind по умолчанию, include flags, min_score=0, limit=10, stable IDs, score/reasons/factors и повторяемость. Явно зафиксировано, что меньшее число priority означает более высокий приоритет. Существующие разделы уже полностью описывают четыре эвристики и атомарный batch apply с optimistic versions, no-op и одним Git commit. git diff --check прошёл. Коммит d36db14.'
created_at: 2026-12-25T02:42:53.0196396Z
updated_at: 2026-12-25T02:44:08.0112571Z
completed_at: 2026-12-25T02:44:08.0112571Z
reopened_at: null
deleted_at: null
---

Дополнить plan недостающими границами priority heuristics, транзакционным контрактом batch apply и правилом меньшего числового приоритета.

<!-- tasking-decompose:fingerprint=d480aaa9cc1cb1679e93880d450b476c932b268f90090aafdf8a45fcdbf5d124:index=0 -->
