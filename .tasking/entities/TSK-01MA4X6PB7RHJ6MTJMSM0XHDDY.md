---
schema: 1
id: TSK-01MA4X6PB7RHJ6MTJMSM0XHDDY
kind: task
title: Атомарное XDG-хранилище группировки
priority: 100
parent: STO-01MA4X5AYB5T9ZC8C81MM5MP0X
created_at: 2026-12-18T15:44:19.303600412Z
updated_at: 2026-12-18T15:44:19.303600412Z
completed_at: null
deleted_at: null
---

Реализовать детерминированные YAML/JSON-файлы в XDG state: глобальные определения групп и отдельные memberships по project hash, без записи в репозиторий и project config. Обеспечить atomic write, пользовательский lock, мягкие tombstones, reload и rebuildable indexes, ограничение путей и обработку повреждённых/устаревших записей без потери валидных групп.
