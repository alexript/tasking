---
schema: 1
id: TSK-01MA4VB6SB352PCBNRP5Q34CY4
kind: task
title: MCP list/get регрессионных планов
priority: 300
parent: STO-01MA4V976QJJR6WB2RQRY8VDEZ
created_at: 2026-12-18T15:11:50.059646821Z
updated_at: 2026-12-18T15:20:30.803738218Z
completed_at: null
deleted_at: null
---

Добавить `tasking_regression_plan_list` с entity_id/include_deleted и `tasking_regression_plan_get` по RPL-ID. Возвращать детерминированные summaries, cases, latest run и counts, для get также canonical Markdown и run history по optional параметру; unknown/deleted parent не подменяет данные, deleted plans скрыты из list по умолчанию.
