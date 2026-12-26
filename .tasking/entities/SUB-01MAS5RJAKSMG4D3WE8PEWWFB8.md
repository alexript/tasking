---
schema: 1
id: SUB-01MAS5RJAKSMG4D3WE8PEWWFB8
kind: subtask
title: Baseline ready-work-ranking
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Baseline ready-work-ranking записан. Сессия newcomer 120x40 en-US: полный прогон Ready Work (открытие r, ranking Transitive blocker → Direct blocker → Older equal-priority task → High priority bug p100, Up/Down и click с обновлением Details, Enter открывает Direct blocker со stable ID, двойное переоткрытие с идентичным порядком, entity_count=9). Первый прогон выявил невыполнимый критерий priority_ranking (expected p100 не рендерится на ready-экране) — исправлено: сценарий version 2, expected ''100'' (BUG-01MASS97ZC6XMMWP7ZCBESYDFX, closed). Повторный прогон RPT-01MASS502D8BRT7999EQR2F6T8: 10/10 критериев, findings=0. Replay RPT-01MASS7WB7Q5X6TFY92MC3Y75V: все критерии same=true, ошибок версий нет. Baseline сохранён через tasking_ux_save_baseline (ready-work-ranking.json/.md), copy_snapshots=false; потребовался allow_stale_server=true, т.к. сервер сам ушёл в server_stale после собственных авто-коммитов — оформлено отдельным открытым багом BUG-01MASS9QZ6MYW7VA53BHA1DQJ6.'
created_at: 2026-12-26T12:38:42.259269101Z
updated_at: 2026-12-26T18:20:24.720125375Z
completed_at: 2026-12-26T18:20:24.720125375Z
reopened_at: null
deleted_at: null
---

tasking_ux_start (persona newcomer, 120x40, сценарий ready-work-ranking) → finish → tasking_ux_save_baseline ready-work-ranking → коммит baselines. Находки — багами под TSK-01MAP2QHH9V7GH7TKY7PVYYYC5. Проверка: replay без ошибок версий.

<!-- tasking-decompose:fingerprint=049f120db020b4a0cf9f1823d38b547eb44084556e30f65e850174acbbe8e998:index=5 -->
