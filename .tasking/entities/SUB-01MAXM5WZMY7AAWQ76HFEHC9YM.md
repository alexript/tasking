---
schema: 1
id: SUB-01MAXM5WZMY7AAWQ76HFEHC9YM
kind: subtask
title: Проверить внешние конфликты и подтверждение потери правок
priority: 30
parent: TSK-01MAVE68DM3QEHT4K0WABFGM1D
depends_on:
    - SUB-01MAXM5WZMY7AAWQ76HE5GZ80J
result: 'Добавлен TestLogicSaveAllExternalConflictPreservesRemainingEdits: первый dirty сохраняется, внешне изменённый второй открывает logic-external и становится активным, третий остаётся dirty с исходным local content. Cancel не перезаписывает external second и не вызывает reload. Существующие TestLogicEditorExternalChangeChoices покрывают reload external, явный overwrite и cancel; TestLogicEditorCloseConfirmsUnsavedChanges проверяет Esc confirmation и сохранение dirty при отмене. go test ./..., go test -race ./..., go vet ./..., go build . прошли; покрытие 84,6%. Коммит dd3c7f8.'
created_at: 2026-12-28T06:07:36.948829265Z
updated_at: 2026-12-28T06:42:11.261984062Z
completed_at: 2026-12-28T06:42:11.261984062Z
reopened_at: null
deleted_at: null
---

Укрепить тесты reload/overwrite/cancel для внешних изменений и Esc-confirmation для dirty buffer, включая поведение Save All при конфликте одного файла без молчаливой перезаписи; выполнить стандартные проверки и покрытие.

<!-- tasking-decompose:fingerprint=7f8b5f29b254c84a61d754b7219eeefa3a3b9e7e58d3e627c65d11e23cd8bcb1:index=1 -->
