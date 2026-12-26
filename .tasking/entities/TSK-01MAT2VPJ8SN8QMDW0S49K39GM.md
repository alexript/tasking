---
schema: 1
id: TSK-01MAT2VPJ8SN8QMDW0S49K39GM
kind: task
title: 'Устойчивость UX-реплея к сдвигу layout: control_id для кликов'
priority: 20
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
result: 'Реализовано в 4 подзадачах (4 коммита): (1) internal/ux/hittest.go — ControlAtPoint, хит-тест точки по Controls с выбором наименьшего перекрывающего контрола; (2) internal/ux/session.go — resolveClickControlID, записываемый шаг клика обогащается control_id из before-снимка, координаты сохраняются как fallback, выполнение не меняется; (3) internal/tui/ux_input.go — injectClick разрешает control_id по текущему layout и падает на записанные координаты при неразрешимом контроле; e2e SimulationScreen-тесты на оба сценария; (4) AGENTS.md и docs/mcp-server.md — документация поведения. Новые отчёты переживают сдвиг вёрстки через control_id, старые реплятся по координатам. Проверки: go test ./..., go vet ./..., go build . — зелёные.'
created_at: 2026-12-26T21:07:13.608624533Z
updated_at: 2026-12-26T21:16:49.85408783Z
completed_at: 2026-12-26T21:16:35.063166562Z
reopened_at: null
deleted_at: null
---

Сделать UX-реплей устойчивым к сдвигу layout: записанные клики должны хранить control_id целевого контрола (с координатами как fallback), чтобы tasking_ux_replay переживал рефакторинги вёрстки. Контекст и варианты решения — в баге BUG-01MAT25BABBQ61GGHJRQVP6FKA. Архитектура: хит-тест чистый в internal/ux по UXSnapshot.Controls (Bounds); запись — в SessionManager.Action (дополнение Click без control_id по before-снимку, выполнение идёт по исходным координатам); реплей — injectClick в internal/tui падает на координаты при неизвестном/невидимом control_id.
