---
schema: 1
id: SUB-01MAP6WTQCRC9ER7ZTVBQEDNDJ
kind: subtask
title: Декомпозиция newAppWithDependencies в internal/tui/app.go
priority: 60
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
result: 'Декомпозиция выполнена (коммит a08416d). newAppWithDependencies (~125 строк) разбит на блоки: resolveAppTheme (выбор темы, fallback к theme.Default и ошибка unknown_theme), newAppBase (литерал App + wiring queueUpdate/mouse capture/фабрик сессий), configurePanels (заголовки виджетов и detailsPanel с onResize), buildLayout (flex-панели detail/body и колбэки дерева), registerActions (регистрация действий, Pages, root layout). Порядок инициализации и поведение сохранены. Проверки: gofmt — чисто, go test ./... — ок, go vet ./... — ок, go build ./... — ок.'
created_at: 2026-12-25T09:00:47.212074912Z
updated_at: 2026-12-26T20:06:56.657867971Z
completed_at: 2026-12-26T20:06:56.657867971Z
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить newAppWithDependencies (123 строки, internal/tui/app.go:165) на осмысленные подфункции (по блокам инициализации) с сохранением точного поведения.

## Проверки

gofmt, go test ./..., go vet ./..., go build .
