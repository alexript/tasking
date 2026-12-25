---
schema: 1
id: BUG-01MAPJ912BP5M7QQ4JWB09T27S
kind: bug
title: 'UX evaluator: критерии со снятым evidence помечаются failed (связь criteria→step snapshots теряется)'
priority: 30
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
created_at: 2026-12-25T12:19:41.259933332Z
updated_at: 2026-12-25T12:19:41.259933332Z
completed_at: null
reopened_at: null
deleted_at: null
---

Что делал: сценарий change-theme, сессия UXS-01MAPGJHS42WYA6NAT3PADTMPG, 45 шагов. Все ключевые действия выполнены и зафиксированы в step-снапшотах: apply session нажат 4 раза (шаги 8, 13, 17, 25 — статус «Session settings applied (temporary)», theme source=session); save в project-конфиг (шаг 41 — «Settings saved», theme value=catppuccin-mocha source=project); user-scope save отклонён (шаг 33 — статус level=error «Error: user configuration is read-only during UX research»); reset project key theme (шаг 44 — theme source=base value=light, статус info).

Что произошло: tasking_ux_finish оценил 9 из 21 критерия как failed, присвоив им единственное evidence «screen-final» вместо шагов, где поведение реально зафиксировано: apply_available, apply_session, save_available, reset_available, reset_project_override, user_write_protected. Примеры: apply_session провален, хотя шаги 8/13/17/25 содержат явный статус применения сессии; user_write_protected провален, хотя шаг 33 содержит error-статус блокировки user-конфигурации. Дополнительно: replay того же отчёта сбрасывает goal_achieved с true на false (source_goal_achieved=true, replay goal_achieved=false), хотя все 45 шагов проигрались и все критерии same:true.

Блокирующий эффект: результат оценки UX-сценариев ненадёжен — подтверждённое поведение помечается невыполненным; доверие к goal_achieved и метрикам criteria снижается, отчёты требуют ручной перепроверки по steps.jsonl.
