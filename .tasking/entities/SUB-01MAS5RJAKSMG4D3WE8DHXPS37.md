---
schema: 1
id: SUB-01MAS5RJAKSMG4D3WE8DHXPS37
kind: subtask
title: Baseline regression-plan-newcomer
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Baseline regression-plan-newcomer записан (tasking auto-commit; .tasking/ux/baselines/regression-plan-newcomer.{json,md}, source report RPT-01MAS7AR7WTKDDTS95VE04QYKW). Сессия: 59 шагов, 8/8 критериев, goal_achieved=true: план создан с кейсом Login (Expected «Login works», enabled), ошибка валидации «Error: Enabled case requires at least one step» показана с сохранением формы, прогон blocked записан со сводкой «Newcomer run summary» (Ctrl+S), история прогонов открыта (regression-run-history), детали читаются при 80x24, иерархия из 3 сущностей сохранена. Проверка: tasking_ux_replay (RPT-01MAS80SG6GRDG2QT05RTF9B7V) — 8/8 критериев совпали, ошибок версий нет. Находка FND-000001 (high) оформлена багом BUG-01MAS81CAHSZ8Y13M36DWG1D53: панель cases недостижима клавиатурой. Baseline сохранён с allow_stale_server=true (сервер на бинарнике до a7ac950; сценарий не затрагивает экран настроек).'
created_at: 2026-12-26T12:38:42.259269101Z
updated_at: 2026-12-26T13:18:44.260992715Z
completed_at: 2026-12-26T13:18:44.260992715Z
reopened_at: null
deleted_at: null
---

tasking_ux_start (persona newcomer, 120x40, сценарий regression-plan-newcomer) → finish → tasking_ux_save_baseline regression-plan-newcomer → коммит .tasking/ux/baselines/regression-plan-newcomer.{json,md}. Находки — багами под TSK-01MAP2QHH9V7GH7TKY7PVYYYC5. Проверка: replay без ошибок версий.

<!-- tasking-decompose:fingerprint=049f120db020b4a0cf9f1823d38b547eb44084556e30f65e850174acbbe8e998:index=1 -->
