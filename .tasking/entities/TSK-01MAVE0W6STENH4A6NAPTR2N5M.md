---
schema: 1
id: TSK-01MAVE0W6STENH4A6NAPTR2N5M
kind: task
title: Атомарное сохранение и валидация парсером
priority: 30
parent: STO-01MAPSTYRKVSRMXAZDF8VX5GG0
depends_on:
    - TSK-01MAVE0VSJ1ZRF64HJWN56Y21N
created_at: 2026-12-27T09:41:31.993173673Z
updated_at: 2026-12-27T09:45:33.337588006Z
completed_at: null
reopened_at: null
deleted_at: null
---

Атомарное сохранение (temp+rename+fsync по образцу internal/storage/atomic.go). Валидация перед сохранением парсером выбранного интерпретатора с диагностикой (файл, позиция, причина). Зафиксировать решение: блокировать сохранение при ошибке парсинга или сохранять с явным подтверждением. Часть истории STO-01MAPSTYRKVSRMXAZDF8VX5GG0.
