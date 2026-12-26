---
schema: 1
id: SUB-01MAS5RJAKSMG4D3WE8CVFWCCH
kind: subtask
title: Baseline grouping-newcomer
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Baseline grouping-newcomer записан (коммит fc640bc: .tasking/ux/baselines/grouping-newcomer.{json,md}, source report RPT-01MAS6XRVHN3EXCVVJNWBE906K). Сессия: 26 шагов, 7/7 критериев, goal_achieved=true. Проверка: tasking_ux_replay (RPT-01MAS78VRNXG5JKD0CY94VV7N1) — все критерии совпали с исходным отчётом, ошибок несовместимости версий нет. Находка FND-000001 оформлена багом BUG-01MAS79CWGFP2W27C962814YZ8 (коммит e711396): клавиатурный выбор заголовка группы не делает group.rename доступным. Baseline сохранён с allow_stale_server=true — сервер работает на бинарнике до коммита a7ac950 (изменения только экрана настроек, сценарий grouping не затрагивает); для последующих сценариев settings-display сервер нужно перезапустить.'
created_at: 2026-12-26T12:38:42.259269101Z
updated_at: 2026-12-26T13:05:43.297807646Z
completed_at: 2026-12-26T13:05:43.297807646Z
reopened_at: null
deleted_at: null
---

tasking_ux_start (persona newcomer, 120x40, сценарий grouping-newcomer) → довести до finished → tasking_ux_save_baseline grouping-newcomer → коммит .tasking/ux/baselines/grouping-newcomer.{json,md}. Находки — багами под TSK-01MAP2QHH9V7GH7TKY7PVYYYC5. Проверка: tasking_ux_replay без ошибок несовместимости версий.

<!-- tasking-decompose:fingerprint=049f120db020b4a0cf9f1823d38b547eb44084556e30f65e850174acbbe8e998:index=0 -->
