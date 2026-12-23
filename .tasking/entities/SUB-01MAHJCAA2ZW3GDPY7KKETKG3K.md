---
schema: 1
id: SUB-01MAHJCAA2ZW3GDPY7KKETKG3K
kind: subtask
title: История запусков в просмотрщике плана
priority: 520
parent: TSK-01MA4VC5HDY620P37AFHQEPF4Y
depends_on:
    - SUB-01MAHJCAA2ABXX1HTQ1C1DZETN
created_at: 2026-12-23T13:45:16.866627333Z
updated_at: 2026-12-23T13:45:16.866627333Z
completed_at: null
reopened_at: null
deleted_at: null
---

В просмотрщике плана показать историю RRN: даты, counts и overall status по каждому запуску; открытие run раскрывает исходный plan digest, результаты (case → статус → заметка) и summary. Повторный запуск после существующих создаёт новую запись, прежние записи не изменяются (append-only). Тесты SimulationScreen.

<!-- tasking-decompose:fingerprint=5c41c3ec279f272410e8e5e5befc7ad2943af8a5512baf1bc75d51746322f87a:index=2 -->
