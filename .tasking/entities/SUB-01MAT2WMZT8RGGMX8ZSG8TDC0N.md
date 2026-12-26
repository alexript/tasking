---
schema: 1
id: SUB-01MAT2WMZT8RGGMX8ZSG8TDC0N
kind: subtask
title: Запись control_id в шаг при записи клика по координатам
priority: 20
parent: TSK-01MAT2VPJ8SN8QMDW0S49K39GM
depends_on:
    - SUB-01MAT2WMK70J54D9ZG49BTTM9Q
result: 'SessionManager.Action (internal/ux/session.go) теперь проходит записываемый шаг через resolveClickControlID: клик без control_id обогащается control_id контрола из before-снимка (ControlAtPoint), координаты в шаге сохраняются как fallback. Выполнение идёт по исходным координатам — поведение TUI не изменилось. Тесты internal/ux/session_click_test.go: 4 кейса (запись control_id по координатам, сохранение заданного control_id, клик мимо контролов не меняется, не-клик действия не тронуты). go test ./internal/ux/... ./internal/mcpserver/... ./internal/service/... — зелёные.'
created_at: 2026-12-26T21:07:44.762382846Z
updated_at: 2026-12-26T21:12:07.25848303Z
completed_at: 2026-12-26T21:12:07.25848303Z
reopened_at: null
deleted_at: null
---

## Что сделать

В SessionManager.Action (internal/ux/session.go): если действие — клик без control_id, но с координатами, выполнить хит-тест по before-снимку и записать найденный control_id в сохраняемый шаг (Action.Canonical для отчёта). Само выполнение идёт по исходным координатам — поведение TUI не меняется, меняется только запись. Координаты сохранять в шаге как fallback.

## Проверки

Юнит-тест с фейк-драйвером: шаг с кликом по координатам записывается с control_id контрола из before-снимка; клик уже содержащий control_id не изменяется; клик вне контролов записывается как раньше. go test ./internal/ux/...
