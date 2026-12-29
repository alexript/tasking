---
schema: 1
id: SUB-01MB08SB2B6Q9TVHQQXNND59CN
kind: subtask
title: Бенчмарки и профилирование горячего пути Select/refresh
priority: 10
parent: TSK-01MAZZMPXN3XWVZF9K950MYBQT
created_at: 2026-12-29T06:46:14.347439301Z
updated_at: 2026-12-29T06:46:14.347439301Z
completed_at: null
reopened_at: null
deleted_at: null
---

Создать бенчмарк-фикстуру на несколько сотен сущностей (эпики/истории/задачи/подзадачи/баги с зависимостями и связями) и benchmark'и горячего пути: Service.Entities, App.Select, App.refresh, renderMarkdown, domain.EntityState, domain.Blocks. Зафиксировать baseline-результаты до оптимизаций в result подзадачи вместе с pprof-профилем узких мест (cpu/alloc). Изменений поведения нет — только измерения.

<!-- tasking-decompose:fingerprint=2726cf403095c1166332bbb9c9a7d1cfd0c8c731ec6d3f116741a94fc5d79152:index=0 -->
