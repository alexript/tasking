---
schema: 1
id: SUB-01MAHK8H936RH17ZVBGZAGEQ6J
kind: subtask
title: Regression watcher events и актуальные списки
priority: 540
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
created_at: 2026-12-23T14:00:41.507827724Z
updated_at: 2026-12-23T14:00:41.507827724Z
completed_at: null
reopened_at: null
deleted_at: null
---

handleExternal в internal/tui/watch.go обрабатывает IsRegressionPlanWatchEvent и IsRegressionRunWatchEvent: Refresh RegressionPlansScreen с сохранением выбранного плана, обновление preview и открытого viewer (план изменён/удалён → закрыть viewer или показать удалённое состояние), outcome колонка и LatestRegressionRun после внешней записи run. Списки актуальны после TUI/MCP записей (form save, run record). Тесты SimulationScreen с storage.WatchProject.

<!-- tasking-decompose:fingerprint=9e29d4e9cab0daeb7d3c4ebbe3e428a576e20778a9e2a85e372cb65f5b887982:index=0 -->
