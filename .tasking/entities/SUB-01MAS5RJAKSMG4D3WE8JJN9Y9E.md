---
schema: 1
id: SUB-01MAS5RJAKSMG4D3WE8JJN9Y9E
kind: subtask
title: Baseline trash-restore
priority: 40
parent: TSK-01MAP2QHH9V7GH7TKY7PVYYYC5
result: 'Выполнено. Сценарий trash-restore прогнан интерактивно (tasking_ux_start/action/finish, persona newcomer, 120x40, en-US, сессия UXS-01MASKFHEJ45EBVCDPE84VR2K2, отчёт RPT-01MASKFHEJ45EBVCDPE84VR2K2, 10 шагов). Корзина открылась через t и показала Deleted parent (с наследованным Inherited child) и Independent child со стабильными ID. Все 11 критериев достигнуты: обе записи в корзине, parent_restored / inherited_child_restored / independent_child_still_deleted / independent_child_restored (стабильный TSK- ID в Details) / original_parent_restored, empty_trash, escape_returns_focus (фокус main.entities), entity_count_preserved = 4. Найдена высокая находка FND-000001: у списка корзины нет клавиатурного фокуса и видимого выделения — Down (дважды), r и Enter не дают эффекта, восстановление работает только кликом мыши; записана как баг BUG-01MASKW380B0RGTQHN8FJCZ9N3 под TSK-01MAP2QHH9V7GH7TKY7PVYYYC5. Сценарий доведён до конца мышью. Baseline trash-restore сохранён (tasking_ux_save_baseline, заменил прежний; allow_stale_server=true, т.к. stale-флаг вызван только служебными авто-коммитами tasking — Go-код между e20fe30 и HEAD не менялся). Проверка: tasking_ux_replay нового baseline — все 11 критериев same, без ошибок несовместимости версий, воспроизводимо (replay RPT-01MASKTWVM8Z1ZCPBTX8NKPF9V).'
created_at: 2026-12-26T12:38:42.259269101Z
updated_at: 2026-12-26T16:45:52.530144208Z
completed_at: 2026-12-26T16:45:52.530144208Z
reopened_at: null
deleted_at: null
---

tasking_ux_start (persona newcomer, 120x40, сценарий trash-restore) → finish → tasking_ux_save_baseline trash-restore → коммит baselines. Находки — багами под TSK-01MAP2QHH9V7GH7TKY7PVYYYC5. Проверка: replay без ошибок версий.

<!-- tasking-decompose:fingerprint=049f120db020b4a0cf9f1823d38b547eb44084556e30f65e850174acbbe8e998:index=4 -->
