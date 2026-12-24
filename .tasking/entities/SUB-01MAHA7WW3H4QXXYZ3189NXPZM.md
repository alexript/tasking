---
schema: 1
id: SUB-01MAHA7WW3H4QXXYZ3189NXPZM
kind: subtask
title: Сохранение ввода при внешних событиях плана
priority: 520
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
depends_on:
    - SUB-01MAHA7WW39NQDTANT0BRGZM2E
    - SUB-01MAHA7WW3T4R4TR6AEZGTGE18
    - SUB-01MAJCC94BVPN58NVHFHAK8RFW
    - SUB-01MAJCCFGNT7G0XR7JPNKTK8V0
result: 'Реализовано (коммит 33ae219). Внешнее изменение редактируемого плана (watcher/MCP) теперь предупреждает в статусе (tui.regression_plan_external_change, цвет Highlight) через notifyExternalRegressionPlanForm в handleExternal; поля формы не перезагружаются, ввод сохраняется. Сохранение с устаревшей версией (storage.ErrVersionConflict) вместо сырой ошибки открывает модал выбора regression-plan-form-conflict (зарегистрирован в transientModePages): текст объясняет конфликт и потерю ввода, кнопки «Перечитать план» (reloadStoredPlan: перечитывает plan+version, сбрасывает originals/cases, dirty=false, статус tui.regression_plan_reloaded) и «Продолжить редактирование» (ввод и форма без изменений); Esc = продолжить. 5 новых ключей во всех 9 локалях через localetl (validate OK). Обновлён TestRegressionPlanFormDirtyConfirmAndConflict (модал, keep/reload, сохранение после перечитывания, SimulationScreen-рендер модала) и добавлен TestExternalRegressionPlanWatcherWarnsEditingForm (реальный watcher: предупреждение без перезагрузки полей, конфликт, reload, merge-сохранение). Проверки: gofmt, go test ./..., go test -race ./internal/tui ./internal/service, go vet ./..., go build . — зелёные.'
created_at: 2026-12-23T11:23:03.427202906Z
updated_at: 2026-12-24T11:37:12.95988823Z
completed_at: 2026-12-24T11:37:12.95988823Z
reopened_at: null
deleted_at: null
---

При внешнем изменении редактируемого плана (watcher-событие плана/MCP) форма не перезагружает поля и показывает предупреждение; сохранение с устаревшей версией даёт понятный конфликт с выбором: перечитать план (с подтверждением потери ввода) или продолжить редактирование. Тесты SimulationScreen.

<!-- tasking-decompose:fingerprint=48870e834299553075ac5e1788f13eab0337d46319f276ecc71bc81318827f61:index=2 -->
