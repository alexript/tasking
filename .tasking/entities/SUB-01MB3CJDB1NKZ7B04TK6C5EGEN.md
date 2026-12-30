---
schema: 1
id: SUB-01MB3CJDB1NKZ7B04TK6C5EGEN
kind: subtask
title: Правка значений встроенных тем и расширение guard-теста контраста
priority: 40
parent: TSK-01MAXWHYK20ANBQYV72D6H8TVZ
depends_on:
    - SUB-01MB3CJDB1NKZ7B04TK4GC2E25
created_at: 2026-12-30T11:50:04.897945883Z
updated_at: 2026-12-30T11:50:04.897945883Z
completed_at: null
reopened_at: null
deleted_at: null
---

Применить согласованные в шаге 1 минимальные значения во встроенных темах (internal/theme, включая TertiaryTextColor и latte Accent — только если они входят в фактическую матрицу провалов) и при необходимости скорректировать неправильный выбор цвета в TUI. Расширить TestBuiltinControlContrast / тот же guard-тест полной матрицей «текст-на-фоне» данных и семантических цветов без дублирования уже проверяемых пар, порог 4.5:1 для всех 7 встроенных тем. Проверить личное видение через SimulationScreen для затронутых экранов; стандартные test/vet/build. GIF/baselines — в финальном шаге 4.

<!-- tasking-decompose:fingerprint=e7a9b6b2ddbf0df7645f00e6e70b90d638fb80284e52358d05468ea02c2588ca:index=2 -->
