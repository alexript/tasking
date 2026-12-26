---
schema: 1
id: SUB-01MAP6WV12TBAJQRW4HWMTAK91
kind: subtask
title: Декомпозиция ShowRegressionRun в internal/tui/regression_run.go
priority: 70
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'ShowRegressionRun разбит на newRegressionRunScreen + initCasesTable/initDetailsPanel/initNoteInput/initLayout + inputCapture. Поведение без изменений (поведение инициализации, клавиши p/f/b/s/n, Tab-цикл, Escape). Проверки: gofmt, go test ./..., go vet ./..., go build . — все пройдены. Коммит: 995e70b.'
created_at: 2026-12-25T09:00:47.522227002Z
updated_at: 2026-12-26T21:56:27.562935217Z
completed_at: 2026-12-26T21:56:27.562935217Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить ShowRegressionRun (120 строк, internal/tui/regression_run.go:41) на осмысленные подфункции (по секциям построения UI) с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; SimulationScreen-тесты регрессионных экранов проходят.
