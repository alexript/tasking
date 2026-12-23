---
schema: 1
id: SUB-01MAH3JNQWFZG3CBFMTBHPW183
kind: subtask
title: Общий слой ReplayReport и CompareReports в internal/ux
priority: 500
parent: TSK-01MA4RB3PK4ZWZ2V0WGBJP88H0
created_at: 2026-12-23T09:26:36.540509902Z
updated_at: 2026-12-23T09:26:36.540509902Z
completed_at: null
reopened_at: null
deleted_at: null
---

Вынести ReplayReport (загрузка отчёта, проверка versions scenario/fixture/rules, изолированная сессия через SessionManager, повтор действий, EvaluateCriteria, сохранение отчёта с ReplayOfReportID) и CompareReports (fixed/new/regressed/unchanged по fingerprint с walk по replay-истории, метрики и дельты, явные несовместимости версий, без агрегированного score) в internal/ux. Перевести MCP tasking_ux_replay и tasking_ux_compare на общий слой, сохранив выходные JSON-схемы и тексты ошибок.
