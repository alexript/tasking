---
schema: 1
id: SUB-01MAT2WN9YVKW6BJ8C03R5CNQW
kind: subtask
title: Fallback на координаты в реплее клика и e2e-тест со сдвигом вёрстки
priority: 30
parent: TSK-01MAT2VPJ8SN8QMDW0S49K39GM
depends_on:
    - SUB-01MAT2WMZT8RGGMX8ZSG8TDC0N
created_at: 2026-12-26T21:07:45.086871692Z
updated_at: 2026-12-26T21:08:02.995629719Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

В injectClick (internal/tui/ux_input.go): если control_id задан, но контрол неизвестен, невидим или disabled — и в шаге есть координаты, выполнить клик по координатам (fallback) вместо ошибки; ошибка сохраняется только когда нет ни резолвящегося control_id, ни координат. Это позволяет старым отчётам реплеиться, а новым — переживать сдвиг вёрстки через control_id.

## Проверки

SimulationScreen/e2e-тест: отчёт с кликом по control_id реплеится после сдвига вёрстки (целевой контрол находится по control_id в новых координатах); клик с неизвестным control_id и координатами выполняется по координатам; клик с неизвестным control_id без координат возвращает ошибку. go test ./internal/tui/... ./internal/mcpserver/...
