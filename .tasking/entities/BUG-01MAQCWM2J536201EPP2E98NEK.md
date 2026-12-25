---
schema: 1
id: BUG-01MAQCWM2J536201EPP2E98NEK
kind: bug
title: 'UX dependencies-validation: A UX session started without an explicit locale pins the interface to the canonical en-US locale'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Исправлено коммитом 56e55d5. Причина: SessionManager.Start закреплял локаль через l10n.SetLocale до создания драйвера, но конструирование UX-приложения (newAppWithDependencies → Config.ApplyLocale) применяло locale из конфигурации глобально и перекрывало пиннг — в пользовательском конфиге ~/.config/tasking/config.yaml закреплено locale: ru-RU, поэтому сессии рендерились по-русски независимо от параметра locale в tasking_ux_start. Лечение: resolved locale теперь проталкивается через SessionOptions → UXDriverOptions → UXAppOptions → appDependencies и применяется последним шагом инициализации приложения. Регрессионные тесты: TestUXAppLocalePinOverridesConfiguredLocale и TestUXDriverSessionLocaleOverridesConfiguredLocale (сквозной: снапшот и биндинги рендерятся на закреплённой локали при конфиге ru-RU). Проверки: gofmt, go vet, go build, go test ./... — зелёные (единичный флак моего нового теста поиска при параллельном прогоне пакета — не воспроизводится изолированно и при повторном прогоне пакета); go test -race ./internal/ux ./internal/mcpserver — зелёные; go test -race ./internal/tui падает на пресуществующей гонке TestConfirmDeleteButtonsAreSeparatedAndSafeToClick (BUG-01MAQ7F97ESREEPTJA8EWE0CN1, не связана с изменением). Важно: исправление в исходниках; работающий процесс MCP-сервера использует старый бинарь — для применения его нужно перезапустить, после чего можно снимать блокировку с SUB-01MAPKYZKRSZKQGNAQS1EV3EXQ.'
created_at: 2026-12-25T20:04:46.290981143Z
updated_at: 2026-12-25T20:25:03.306350951Z
completed_at: 2026-12-25T20:25:03.306350951Z
reopened_at: null
deleted_at: null
---

## User scenario

dependencies-validation

## Steps to reproduce

Review the linked snapshots and action log for the observed sequence.

## Expected

A UX session started without an explicit locale pins the interface to the canonical en-US locale

## Actual

The session was started without an explicit locale; every snapshot shows the interface in Russian (bindings like "зависимости", status "Ошибка: ... цикл зависимостей"), while AGENTS.md declares the canonical baseline locale is en-US with the scenario default en-US.

## Impact

Baselines recorded from such sessions contain localized text and cannot serve as canonical en-US baselines; criteria matching on English status text (Error:) fail under other locales

## Evidence

- Report: `RPT-01MAQCHTM534XM3E0WJYC7QN34`
- `action-log`: `steps.jsonl`
- `screen-step-000021-after`: `screens/step-000021-after.json`

<!-- tasking-ux:fingerprint=a66a9ff928cb0511da68561ee7ff39286299bb6bce5f17dcb9d76c844c29db8a -->
