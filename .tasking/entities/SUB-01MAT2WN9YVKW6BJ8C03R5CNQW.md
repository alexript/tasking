---
schema: 1
id: SUB-01MAT2WN9YVKW6BJ8C03R5CNQW
kind: subtask
title: Fallback на координаты в реплее клика и e2e-тест со сдвигом вёрстки
priority: 30
parent: TSK-01MAT2VPJ8SN8QMDW0S49K39GM
depends_on:
    - SUB-01MAT2WMZT8RGGMX8ZSG8TDC0N
result: 'injectClick (internal/tui/ux_input.go): клик с control_id разрешает контрол по текущему layout; при неизвестном/невидимом/disabled контроле выполняется fallback на записанные координаты; ошибка возвращается только когда нет ни резолвящегося control_id, ни координат (пара 0,0 трактуется как «координаты не записаны»). E2E-тесты internal/tui/ux_click_fallback_test.go на SimulationScreen: клик с неизвестным control_id и координатами попадает в цель; клик с control_id + устаревшими координатами (симуляция сдвига вёрстки) привязывается к контролу по control_id. go test ./internal/tui/... — зелёные, включая TestUXDriverRejectsInvalidInput.'
created_at: 2026-12-26T21:07:45.086871692Z
updated_at: 2026-12-26T21:14:25.780371199Z
completed_at: 2026-12-26T21:14:25.780371199Z
reopened_at: null
deleted_at: null
---

## Что сделать

В injectClick (internal/tui/ux_input.go): если control_id задан, но контрол неизвестен, невидим или disabled — и в шаге есть координаты, выполнить клик по координатам (fallback) вместо ошибки; ошибка сохраняется только когда нет ни резолвящегося control_id, ни координат. Это позволяет старым отчётам реплеиться, а новым — переживать сдвиг вёрстки через control_id.

## Проверки

SimulationScreen/e2e-тест: отчёт с кликом по control_id реплеится после сдвига вёрстки (целевой контрол находится по control_id в новых координатах); клик с неизвестным control_id и координатами выполняется по координатам; клик с неизвестным control_id без координат возвращает ошибку. go test ./internal/tui/... ./internal/mcpserver/...
