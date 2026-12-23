---
schema: 1
id: SUB-01MAHA7WW39NQDTANT0BRGZM2E
kind: subtask
title: Список regression cases и операции
priority: 510
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
depends_on:
    - SUB-01MAHA7WW3T4R4TR6AEZGTGE18
created_at: 2026-12-23T11:23:03.427202906Z
updated_at: 2026-12-23T21:19:31.3510689Z
completed_at: null
reopened_at: null
deleted_at: null
---

В форме плана добавить упорядоченный список cases с отображением title, priority, enabled. Реализовать добавление (n), дублирование (Ctrl+D), удаление (Del) и reorder (Ctrl+Up/Down) с сохранением IDs существующих cases и генерацией уникальных ID для новых. Сохранение плана должно записывать текущий порядок и все изменения списка. Тесты SimulationScreen на операции, порядок, IDs и сохранение.
