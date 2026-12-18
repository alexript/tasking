---
schema: 1
id: TSK-01MA4RMW8049QRSD5Z12CGP9HG
kind: task
title: Объяснимый алгоритм похожести
priority: 200
parent: STO-01MA4RJTZ9EQ1N22NKQHZVTF7V
created_at: 2026-12-18T14:24:41.216323688Z
updated_at: 2026-12-18T15:19:08.654537664Z
completed_at: null
deleted_at: null
---

Реализовать локальный score по title, description, result, kind и структурным признакам с явными весами. Нормализовать Unicode/case/whitespace, учитывать русские и английские токены; для каждого кандидата возвращать matched fields/terms и вклад факторов. Зафиксировать диапазон score и поведение пустых/одинаковых текстов без сетевых или LLM-вызовов.
