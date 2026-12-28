---
schema: 1
id: SUB-01MAXHNQ9TPR674AY8DF30YK38
kind: subtask
title: Проверить применение внешних изменений reload
priority: 40
parent: TSK-01MAVE76CXPRDN7Y7J43SDWNN7
result: TestLogicViewerReloadAppliesExternalChangesThroughQueue теперь проверяет не только замену текста и external-update marker, но и фактический readinessRule=after после r через Service.CallLogicHook. Реальная клавиша r вызывается общим reloadAndWait; UI queue применяет обновлённый viewer. TestLogicReloadKeepsDirtyEditorContent подтверждает сохранение dirty правок и внешнего файла без перезаписи. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,6%. Коммит 13e7139.
created_at: 2026-12-28T05:23:49.690201152Z
updated_at: 2026-12-28T05:31:20.555825979Z
completed_at: 2026-12-28T05:31:20.555825979Z
reopened_at: null
deleted_at: null
---

Укрепить SimulationScreen-тесты: внешняя правка применяется к активному engine после r без пересборки, viewer обновляется через UI queue, dirty buffer сохраняется.

<!-- tasking-decompose:fingerprint=e738cc1baa99874610c8faa780ac7725268ae8cdb9afe2cb1a394a2064820090:index=0 -->
