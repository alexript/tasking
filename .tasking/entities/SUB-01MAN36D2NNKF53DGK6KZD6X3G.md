---
schema: 1
id: SUB-01MAN36D2NNKF53DGK6KZD6X3G
kind: subtask
title: Добавить session restart в UX harness
priority: 700
parent: TSK-01MA4QD6YHQJ971DGE8ANHTEX1
result: 'Добавлено действие `restart` в ux.Action и UXActionInput. Оно явно сохраняет текущий Session через state.Save, повторно загружает state.Load и применяет selected/tree proportion с Refresh для того же isolated app; обычные UX sessions по-прежнему не пишут session автоматически. Тесты подтверждают selection/proportion restoration, создание XDG state и fallback при deleted ID. Реальный stdio MCP вызов включён в action sequence, replay и baseline; схема и документация обновлены. Пройдены gofmt, go test ./..., go vet ./..., go build. Race недоступен на windows/arm64. Код: commit c84121f Add session restart action to UX harness.'
created_at: 2026-12-24T22:36:52.1811804Z
updated_at: 2026-12-24T22:46:33.5484899Z
completed_at: 2026-12-24T22:46:33.5484899Z
reopened_at: null
deleted_at: null
---

Добавить управляемое restart action: flush и повторная загрузка XDG session для того же isolated project, восстановление selection/branches/proportions и перерисовка. Проверить protocol/replay и fallback при отсутствии прежнего ID.

<!-- tasking-decompose:fingerprint=d11c754531b10881400c44802f9a5d639aa50661e7b93249146ea7170d6d49e4:index=0 -->
