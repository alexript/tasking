---
schema: 1
id: SUB-01MAJCC94BVPN58NVHFHAK8RFW
kind: subtask
title: Форма regression case и валидация
priority: 511
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
depends_on:
    - SUB-01MAHA7WW39NQDTANT0BRGZM2E
created_at: 2026-12-23T21:19:38.6359063Z
updated_at: 2026-12-23T21:19:53.1581759Z
completed_at: null
reopened_at: null
deleted_at: null
---

Добавить отдельную форму редактирования regression case с полями title, preconditions, steps (многострочно), expected, priority, enabled. Реализовать field-level ошибки для enabled case без title, expected или steps, сохранение изменений в список формы плана и отмену без потери остального ввода. Тесты SimulationScreen.
