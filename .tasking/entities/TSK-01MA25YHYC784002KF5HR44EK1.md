---
schema: 1
id: TSK-01MA25YHYC784002KF5HR44EK1
kind: task
title: Вычислять стабильные fingerprints UX-находок
priority: 61
parent: STO-01MA25S37XFTJPV45VVVJERFJC
created_at: 2026-12-17T14:19:26.540246304Z
updated_at: 2026-12-18T10:59:00.334166322Z
completed_at: 2026-12-18T10:59:00.334166322Z
deleted_at: null
---

Определить каноническое представление находки на основе category/rule, scenario, screen, control_id и нормализованных expected/actual. Вычислять стабильный fingerprint и сохранять его в отчёте и Markdown-маркере <!-- tasking-ux:fingerprint=... -->.

Исключить из fingerprint временные пути, report_id, timestamp и косметическое форматирование.

## Критерии готовности
- Повторные исследования одной проблемы дают одинаковый fingerprint.
- Изменение сути проблемы меняет fingerprint.
- Table-driven тесты покрывают нормализацию Unicode, пробелов и нестабильных данных.
