---
schema: 1
id: TSK-01MA0JVVD56N7E12GVBCX5FZJJ
kind: task
title: Сделать индекс состояний инкрементальным
priority: 45
parent: STO-01MA0JRCCKE9NTVJF31G5STZBP
created_at: 2026-12-16T23:26:40.5495291Z
updated_at: 2026-12-17T11:47:22.544396072Z
completed_at: 2026-12-17T11:47:22.544396072Z
deleted_at: null
---

query/index.go:240-245 rebuildStates() вызывается на каждый Apply/Remove — полный проход со всеми EntityState (обход предков + рекурсивный isDone), O(N·depth) на каждую мутацию. PLAN 5.1: «обновляются только затронутые индексы». Сделать пересчёт состояний инкрементальным (затронутая сущность + предки + потомки), сохранить тест эквивалентности TestIndexIncrementalUpdatesMatchRebuild. Связано с производностью этапа 6.
