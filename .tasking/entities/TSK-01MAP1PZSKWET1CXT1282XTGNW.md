---
schema: 1
id: TSK-01MAP1PZSKWET1CXT1282XTGNW
kind: task
title: Общий каркас для TUI-форм UX-ресурсов
priority: 20
parent: STO-01MAP1NXQ3YVSV1KVXAYP9CGHN
created_at: 2026-12-25T07:30:12.915514434Z
updated_at: 2026-12-26T12:29:09.690249384Z
completed_at: 2026-12-26T12:29:09.690249384Z
reopened_at: null
deleted_at: null
---

## Проблема

Четыре TUI-формы UX-ресурсов дублируют каркас: persona_form.go (791 строк), fixture_form.go (589), criteria_form.go (543), regression_plan_form.go (480). Повторяются: сборка tview.Form + Flex, кнопки save/cancel и их обработчики, `readonlyInput` (persona_form.go:107 — вероятно, используется и другими формами или продублирован), inputCapture с обработкой Esc/Tab, dirty-state и подтверждение потери изменений, заголовок через l10n.Tr, smoke-стейты персоны.

## Что сделать

- Выделить общий базовый компонент формы (например resourceFormBase) с save/cancel, dirty-tracking, inputCapture, readonlyInput.
- Перевести четыре формы на базу, оставив в каждой только специфичные поля и валидацию.
- Проверить key bindings, фокус и поведение Esc/Cancel через существующие SimulationScreen-тесты.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; UX-сценарии изменения темы/ресурсов проходят.
