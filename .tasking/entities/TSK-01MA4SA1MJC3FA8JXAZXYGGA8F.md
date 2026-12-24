---
schema: 1
id: TSK-01MA4SA1MJC3FA8JXAZXYGGA8F
kind: task
title: Регрессионные и concurrency-тесты приоритетов
priority: 800
parent: STO-01MA4S6KEBWFRBE8WNSBZB1SXX
created_at: 2026-12-18T14:36:14.866558378Z
updated_at: 2026-12-24T23:31:40.236124Z
completed_at: 2026-12-24T23:31:40.236124Z
reopened_at: null
deleted_at: null
---

Покрыть нулевые/отрицательные/большие priority по доменным правилам, равные scores, пустой проект, циклы и broken storage, done/deleted и Unicode-текст в reasons. Отдельно проверить параллельные adjust/update, stale versions, rollback при ошибке среднего файла, watcher/reload, byte-identical no-op и неизменность readiness/dependencies/completion.
