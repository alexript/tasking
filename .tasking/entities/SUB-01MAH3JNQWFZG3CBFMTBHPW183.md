---
schema: 1
id: SUB-01MAH3JNQWFZG3CBFMTBHPW183
kind: subtask
title: Общий слой ReplayReport и CompareReports в internal/ux
priority: 500
parent: TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0
result: 'Коммит c83cd2b. internal/ux/replay.go: ReplayReport(ctx, *SessionManager, projectRoot, reportID) — загрузка отчёта, проверка scenario/fixture/rules версий с прежними текстами ошибок, изолированная сессия (Start/Action/Finish через переданный SessionManager), EvaluateCriteria по последнему снапшоту, BuildReport с ReplayOfReportID, сохранение в runs store, CompareReplayCriteria (CriterionComparison). ReplayOutcome{Baseline, Current, Criteria, Paths}. internal/ux/compare.go: CompareReports(baseline, current, history) → ReportComparison{Fixed/New/Regressed/Unchanged []FindingDelta (fingerprint с fallback FingerprintFinding), Metrics/Дельта (steps/returns/deadlocks/rule_findings/goal_changed), Incompatibilities}; regressed через walk ReplayOfReportID-цепочки с ошибками history наружу; без агрегированного score. MCP tasking_ux_replay/tasking_ux_compare переведены на общий слой; выходные JSON-схемы сохранены (UXCriterionComparison/UXFindingComparison/UXMetrics/UXMetricsDelta = type-алиасы ux-типов, Paths сохранён). Тесты: ux CompareReports (fixed/new/unchanged/regressed через history, метрики, несовместимости, ошибка history), ReplayReport (фейк-драйвер: 2 действия, отчёт сохранён с ReplayOfReportID, критерии, исходник не тронут; scenario/fixture mismatch без старта сессии). mcpserver TestUXReplay/TestUXCompare и весь пакет зелёные; go test ./..., -race (ux, mcpserver), vet, build, coverage 83.4%.'
created_at: 2026-12-23T09:26:36.540509902Z
updated_at: 2026-12-23T09:44:47.22397861Z
completed_at: 2026-12-23T09:44:47.22397861Z
reopened_at: null
deleted_at: null
---

Вынести ReplayReport (загрузка отчёта, проверка versions scenario/fixture/rules, изолированная сессия через SessionManager, повтор действий, EvaluateCriteria, сохранение отчёта с ReplayOfReportID) и CompareReports (fixed/new/regressed/unchanged по fingerprint с walk по replay-истории, метрики и дельты, явные несовместимости версий, без агрегированного score) в internal/ux. Перевести MCP tasking_ux_replay и tasking_ux_compare на общий слой, сохранив выходные JSON-схемы и тексты ошибок.
