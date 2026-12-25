---
schema: 1
id: SUB-01MAP4T8R0EHS9JMXSZZMRFBWH
kind: subtask
title: Перевести PersonaForm на resourceFormBase
priority: 20
parent: TSK-01MAP1PZSKWET1CXT1282XTGNW
depends_on:
    - SUB-01MAP4T8ANKA8KW4C0EZNX0MWN
result: 'PersonaForm переведён на resourceFormBase: встраивание базы вместо app/Form/Layout/saveButton/cancelButton, addSaveCancelButtons(form.save, form.cancel), setTitle + show через базу (f.resourceFormBase.show). Специфика формы (панель целей, inputCapture, preview, duplicate, smoke, save/валидация, закрытие с учётом ux-browser) сохранена. Файл: 791 → 762 строки. Проверки: gofmt, go vet, go build, go test ./internal/tui/ и go test ./... зелёные; go test -race ./... зелёный кроме флаки TestTerminalExitDoesNotWaitForGrandchild (internal/acp, падает по таймауту только под полной параллельной нагрузкой, в изоляции проходит 3/3, не связан с изменением). Коммит: f1ed13f refactor(tui): migrate PersonaForm onto resourceFormBase'
created_at: 2026-12-25T08:24:26.112864135Z
updated_at: 2026-12-25T08:34:22.884285593Z
completed_at: 2026-12-25T08:34:22.884285593Z
reopened_at: null
deleted_at: null
---

## Что сделать

Перевести internal/tui/persona_form.go (791 строка) на resourceFormBase: сборка формы и кнопок, readonlyInput для id/version, show/close через базовые helpers. Специфичное оставить в форме: панель целей, inputCapture с фокус-обходом goals, preview (Ctrl+P), duplicate (Ctrl+D), smoke (Ctrl+T), save/валидация/запись.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; SimulationScreen-тесты persona_form проходят.
