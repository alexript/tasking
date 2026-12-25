---
schema: 1
id: SUB-01MAPFGNQ8M55F7RT1NVECCAN7
kind: subtask
title: 'Baselines ядра MVP: find-and-edit-task, change-theme'
priority: 10
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: "Baselines для ядра MVP созданы (2 сценария, persona newcomer, 120x40, copy_snapshots=true, авто-коммиты MCP-сервера):\n\n1. find-and-edit-task — сессия UXS-01MAPFJKJ9RV0FJV37M56WPQHG, отчёт RPT-01MAPFJKJ9RV0FJV37M56WPQHG (31 шаг). Baseline: .tasking/ux/baselines/find-and-edit-task.{json,md} (коммит 447123d). Найден баг BUG-01MAPFVGQ55ZHPM198K4ZKYGW0 (Enter в search.query переводит фокус в фильтры вместо открытия результата).\n\n2. change-theme — сессия UXS-01MAPGJHS42WYA6NAT3PADTMPG, отчёт RPT-01MAPGJHS42WYA6NAT3PADTMPG (45 шагов: 8 тем в dropdown, apply session, project-save Mocha, user-write блокировка, reset project key). Baseline: .tasking/ux/baselines/change-theme.{json,md} (коммит 745eeda). Replay нового baseline: 45/45 шагов, finished, все критерии same:true — воспроизводимость подтверждена.\n\nЗарегистрированы баги доработки tasking: BUG-01MAPJ912BP5M7QQ4JWB09T27S (evaluator теряет связь criteria→step snapshots: 9/21 критериев failed при наличии evidence; replay сбрасывает goal_achieved) и BUG-01MAPJ99F1Y91XABQ8Q3SFFNES (rule-проверки affordance/label ложно срабатывают на settings — chevron \U000F0043 рендерится, но не виден правилам).\n\nОграничение покрытия: в change-theme темы Frappe/Latte/Macchiato видны в dropdown, но не выбирались по отдельности — соответствующие criteria формально не достигнуты (зафиксировано в отчёте; baseline валиден для регрессий)."
created_at: 2026-12-25T11:31:26.056176851Z
updated_at: 2026-12-25T12:20:00.140573803Z
completed_at: 2026-12-25T12:20:00.140573803Z
reopened_at: null
deleted_at: null
---

## Что сделать

Прогнать и сохранить baselines (persona newcomer, 120x40) для ядра MVP:

- find-and-edit-task
- change-theme

Для каждого: tasking_ux_start → довести сценарий до finished → tasking_ux_save_baseline → коммит .tasking/ux/baselines/<name>.{json,md}. Находки оформлять багами под task TSK-01MAP2QHH9V7GH7TKY7PVYYYC5, не прерывая запись baseline.

## Проверки

Каждый baseline проходит tasking_ux_replay без ошибок несовместимости версий; git-рабочее дерево чисто после коммита.
