---
schema: 1
id: TSK-01MAT2VPJ8SN8QMDW0S49K39GM
kind: task
title: 'Устойчивость UX-реплея к сдвигу layout: control_id для кликов'
priority: 20
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
created_at: 2026-12-26T21:07:13.608624533Z
updated_at: 2026-12-26T21:16:35.063166562Z
completed_at: 2026-12-26T21:16:35.063166562Z
reopened_at: null
deleted_at: null
---

Сделать UX-реплей устойчивым к сдвигу layout: записанные клики должны хранить control_id целевого контрола (с координатами как fallback), чтобы tasking_ux_replay переживал рефакторинги вёрстки. Контекст и варианты решения — в баге BUG-01MAT25BABBQ61GGHJRQVP6FKA. Архитектура: хит-тест чистый в internal/ux по UXSnapshot.Controls (Bounds); запись — в SessionManager.Action (дополнение Click без control_id по before-снимку, выполнение идёт по исходным координатам); реплей — injectClick в internal/tui падает на координаты при неизвестном/невидимом control_id.
