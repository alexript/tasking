---
schema: 1
id: SUB-01MAS5RJAKSMG4D3WE8FEQJZR5
kind: subtask
title: Baseline settings-display
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Сценарий settings-display пройден (UXS-01MASCSFFV2EJX9R4Z2BAED1MF): auto/always/never переключены с Apply session (иконки/скруглённые рамки в always, текстовые маркеры/прямоугольные рамки в never и auto без NERDFONT), скроллбары переключены туда-обратно, пропорции дерева [ и ] (12↔19), проверены main/Search/Documents/Help/форма редактирования на 120x40 и 80x24, сохранено с Save scope=project («Settings saved»), 9/9 критериев, entity_count=4, выбор и ID стабильны. Baseline settings-display сохранён (.tasking/ux/baselines, авто-коммит 420cf6f). Replay отчёта без ошибок версий: 40 шагов, все критерии совпали (RPT-01MASD6VF27A9GNV61HVS4RV5E). Находки заведены багами: BUG-01MASD6JVX4YDXV5T4P07APHYB (low, двойная рамка фокусной панели в never/auto), BUG-01MASD6K456AECY8KQA2RP4S67 (medium, в Help не показаны клавиши действий). Примечание: после авто-коммитов сервер помечен server_stale (бинарник 52556af, HEAD 2041dc1) — перед массовым обновлением baselines перезапустить MCP-сервер со свежей сборкой.'
created_at: 2026-12-26T12:38:42.259269101Z
updated_at: 2026-12-26T14:49:16.948388283Z
completed_at: 2026-12-26T14:49:16.948388283Z
reopened_at: null
deleted_at: null
---

tasking_ux_start (persona newcomer, 120x40, сценарий settings-display) → finish → tasking_ux_save_baseline settings-display → коммит baselines. Находки — багами под TSK-01MAP2QHH9V7GH7TKY7PVYYYC5. Проверка: replay без ошибок версий.

<!-- tasking-decompose:fingerprint=049f120db020b4a0cf9f1823d38b547eb44084556e30f65e850174acbbe8e998:index=2 -->
