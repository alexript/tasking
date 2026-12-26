---
schema: 1
id: SUB-01MAP6WVP4MZ4MZKT309A7W269
kind: subtask
title: Декомпозиция StartUXDriver в internal/tui/ux_driver.go
priority: 90
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'StartUXDriver разбит на: uxScreenSize (размеры по умолчанию), abortUXDriverStart (откат частичного старта), newUXDriver, installEventHooks (after-draw/input-capture/mouse-capture), mountScreen, runApp (горутина Run), awaitFirstDraw (ожидание первого кадра и проверки ctx/runDone), watchLifetime (закрытие по контексту). Порядок инициализации, обработка ошибок и cleanup сохранены. Проверки: gofmt, go test ./..., go vet ./..., go build . — все пройдены. Коммит: 04f641a.'
created_at: 2026-12-25T09:00:48.196159493Z
updated_at: 2026-12-26T22:04:34.960616434Z
completed_at: 2026-12-26T22:04:34.960616434Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить StartUXDriver (114 строк, internal/tui/ux_driver.go:69) на осмысленные подфункции с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
