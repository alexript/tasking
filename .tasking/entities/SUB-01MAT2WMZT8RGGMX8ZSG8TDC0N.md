---
schema: 1
id: SUB-01MAT2WMZT8RGGMX8ZSG8TDC0N
kind: subtask
title: Запись control_id в шаг при записи клика по координатам
priority: 20
parent: TSK-01MAT2VPJ8SN8QMDW0S49K39GM
depends_on:
    - SUB-01MAT2WMK70J54D9ZG49BTTM9Q
created_at: 2026-12-26T21:07:44.762382846Z
updated_at: 2026-12-26T21:08:02.632509041Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

В SessionManager.Action (internal/ux/session.go): если действие — клик без control_id, но с координатами, выполнить хит-тест по before-снимку и записать найденный control_id в сохраняемый шаг (Action.Canonical для отчёта). Само выполнение идёт по исходным координатам — поведение TUI не меняется, меняется только запись. Координаты сохранять в шаге как fallback.

## Проверки

Юнит-тест с фейк-драйвером: шаг с кликом по координатам записывается с control_id контрола из before-снимка; клик уже содержащий control_id не изменяется; клик вне контролов записывается как раньше. go test ./internal/ux/...
