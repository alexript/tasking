---
schema: 1
id: SUB-01MAP4T8R0EHS9JMXSZZMRFBWH
kind: subtask
title: Перевести PersonaForm на resourceFormBase
priority: 20
parent: TSK-01MAP1PZSKWET1CXT1282XTGNW
depends_on:
    - SUB-01MAP4T8ANKA8KW4C0EZNX0MWN
created_at: 2026-12-25T08:24:26.112864135Z
updated_at: 2026-12-25T08:24:45.86801618Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Перевести internal/tui/persona_form.go (791 строка) на resourceFormBase: сборка формы и кнопок, readonlyInput для id/version, show/close через базовые helpers. Специфичное оставить в форме: панель целей, inputCapture с фокус-обходом goals, preview (Ctrl+P), duplicate (Ctrl+D), smoke (Ctrl+T), save/валидация/запись.

## Проверки

gofmt, go test ./..., go test -race ./..., go vet ./..., go build .; SimulationScreen-тесты persona_form проходят.
