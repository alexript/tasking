---
schema: 1
id: TSK-01MA0K35WAVDC9CM1CQSADPG7V
kind: task
title: Показывать blocked_candidates и причины в TUI при отсутствии готовых
priority: 30
parent: STO-01MA0JRT2BNFPFXQS8CMR14YQX
created_at: 2026-12-16T23:30:40.6502134Z
updated_at: 2026-12-17T09:35:02.023552223Z
completed_at: 2026-12-17T09:35:02.023552223Z
deleted_at: null
---

PLAN 5.4: если кандидатов нет, возвращаются ближайшие заблокированные сущности и список причин. tui/agent.go:107-110 при recommendation.Selected == nil показывает только fmt.Sprintf("No ready work candidates; %d blocked candidates", ...) — ни сущности, ни причины блокировки не видны. Отобразить список blocked_candidates с blocking_dependencies и применённые фильтры, при пустом списке — явное сообщение; тест через SimulationScreen.
