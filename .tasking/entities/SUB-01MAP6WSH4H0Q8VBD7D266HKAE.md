---
schema: 1
id: SUB-01MAP6WSH4H0Q8VBD7D266HKAE
kind: subtask
title: Декомпозиция ShowSettings в internal/tui/settings.go
priority: 20
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'ShowSettings (168 строк) разбит на newSettingsScreen + configureGeneral/configureGit/configureSearch/configurePriorities/configureAgentsAndKeys + buildSettingsForm/buildSettingsButtons/buildSettingsLayout + inputCapture; список reset-ключей выделен в settingsResetKeys (используется также в Reset). Поведение сохранено. Проверки: gofmt, go vet ./..., go build ., go test ./... — зелёные. Коммит 618e1f3.'
created_at: 2026-12-25T09:00:45.988008701Z
updated_at: 2026-12-25T09:20:56.271117835Z
completed_at: 2026-12-25T09:20:56.271117835Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить ShowSettings (168 строк, internal/tui/settings.go:150) на осмысленные подфункции (по блокам построения UI-секций и ветвлениям) с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; SimulationScreen-тесты настроек проходят.
