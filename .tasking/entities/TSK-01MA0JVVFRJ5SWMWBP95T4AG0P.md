---
schema: 1
id: TSK-01MA0JVVFRJ5SWMWBP95T4AG0P
kind: task
title: Определить правило завершения заблокированной сущности
priority: 50
parent: STO-01MA0JRCCKE9NTVJF31G5STZBP
created_at: 2026-12-16T23:26:40.6325691Z
updated_at: 2026-12-16T23:26:40.6325691Z
completed_at: null
deleted_at: null
---

domain/status.go:122-124 запрещает Complete при незавершённых зависимостях (ErrEntityBlocked), тогда как PLAN 2.5 описывает ручное завершение через completed_at без такого ограничения. Требуется решение: либо зафиксировать ужесточение в PLAN.md (и тогда оставить как есть), либо ослабить код до соответствия плану. Зафиксировать выбранное в PLAN.md при изменении архитектурного решения.
