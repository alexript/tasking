---
schema: 1
id: SUB-01MAHK8H936RH17ZVBGZAGEQ6J
kind: subtask
title: Regression watcher events и актуальные списки
priority: 470
parent: TSK-01MA4VC5KN3QS3BFGK8TB3R00V
result: 'Коммит ea1b657: handleExternal (internal/tui/watch.go) обрабатывает regression plan/run события до resource-ветки — ApplyExternal + refreshExternalRegressions. План изменён: Refresh RegressionPlansScreen с сохранением выбранного плана (selectedPlan/planIndex в regressions.go) и refreshRegressionViewer; план удалён (soft-delete через DeletedAt или физически через Removed): открытый viewer (и активный run screen того же плана) закрывается, план исчезает из списка. Внешняя запись run обновляет outcome-колонку и preview браузера. TUI-записи (form save) уже обновляли список. Тесты: TestExternalRegressionPlanWatcherUpdatesScreens (переименование/описание/выбор/удаление + закрытие viewer), TestExternalRegressionRunWatcherUpdatesOutcome (outcome после внешней записи) — channel-паттерн pumpUntil без гонок. go test ./..., -race, vet, build, coverage 83.5% — зелёные.'
created_at: 2026-12-23T14:00:41.507827724Z
updated_at: 2026-12-23T14:09:08.914519844Z
completed_at: 2026-12-23T14:09:08.914519844Z
reopened_at: null
deleted_at: null
---

handleExternal в internal/tui/watch.go обрабатывает IsRegressionPlanWatchEvent и IsRegressionRunWatchEvent: Refresh RegressionPlansScreen с сохранением выбранного плана, обновление preview и открытого viewer (план изменён/удалён → закрыть viewer или показать удалённое состояние), outcome колонка и LatestRegressionRun после внешней записи run. Списки актуальны после TUI/MCP записей (form save, run record). Тесты SimulationScreen с storage.WatchProject.

<!-- tasking-decompose:fingerprint=9e29d4e9cab0daeb7d3c4ebbe3e428a576e20778a9e2a85e372cb65f5b887982:index=0 -->
