---
schema: 1
id: SUB-01MB40HVQSJ4AGHQ5787517CTF
kind: subtask
title: Обновить baselines delete-confirm-cancel и trash-restore до goal_achieved=true
priority: 40
parent: TSK-01MB12XTQVZ7E9VKVX0SX0C1JN
depends_on:
    - SUB-01MB40HVQSJ4AGHQ57850NHQT2
created_at: 2026-12-30T17:39:18.393980316Z
updated_at: 2026-12-30T17:39:18.393980316Z
completed_at: null
reopened_at: null
deleted_at: null
---

Привести к `goal_achieved=true` ещё два baseline, найденных полным аудитом `report.goal_achieved` в `.tasking/ux/baselines/*.json`: `delete-confirm-cancel` (сейчас `RPT-01MB3QBHH...`, цепочка replay-of-replay, падает `neighbor_selected_after_delete`) и `trash-restore` (исходный `RPT-01MASKF...`, `goal=false` из-за записанного в 2026-12-26 дефекта клавиатурной навигации корзины; в текущем TUI клавиша `r` restore на списке корзины уже работает — проверено `TestNonTransientPageHintsContract`). Работать на свежем `server_stale=false` MCP (проверить/перезапустить по инструкции AGENTS). Важно: открытая задача `TSK-01MB0V3HX253NQXB0NM7VRA72F` тоже упоминает перезапись `trash-restore` (и `search-entity-filters`, который уже goal=true) — перед правкой `trash-restore` проверить `git log`/`source_report_id` и статус `TSK-01MB0V3HX...`: если `trash-restore` уже обновлён на goal=true — не дублировать, просто проверить replay/compare и указать в result. Для `delete-confirm-cancel`: провести fresh UX-прогон (`locale: en-US`) строго по цели сценария с реальными модальными кнопками/клавишами подтверждения (Cancel/Esc не удаляют; подтверждение удаления ветки через Enter на кнопке подтверждения или `control_id` кнопки модалки — не слепые координаты `(58,21)`, которые попадают мимо модалки). Проверить, какая сущность реально выбирается после подтверждения удаления ветки `Delete task` с ребёнком: сценарий в описании критерия говорит «a valid neighboring or parent entity», а `expected` жёстко задан `Neighbor task`. Если TUI выбирает валидного соседа/родителя, но не именно `Neighbor task`, скорректировать формулировку/`expected` критерия (или убрать слишком жёсткий `expected` в пользу проверки валидного выбора/`main.details` обновления без stale deleted Details — обосновать по реальному поведению и описанию сценария, не ослабляя смысл проверки «ветка удалилась, выбор перешёл на живую соседнюю/родительскую сущность») и обновить YAML сценария в `.tasking/ux/scenarios/delete-confirm-cancel.yaml`. Проверить остальные критерии (`escape_preserves_child`, `trash_preserves_task`, `trash_preserves_child`, `repeat_delete_harmless` и др.) — все должны быть achieved=true в отчёте и `goal_achieved=true` (проверять по `EvaluateCriteria`/критериям отчёта, не только флагу агента). Для `trash-restore` (если обновляем сами): свежий прогон, реально проходящий клавиатурную навигацию/восстановление (`trash_navigation` или актуальный критерий сценария — сверить YAML сценария `trash-restore` и его критерии; если критерий противоречит текущему исправленному поведению TUI, согласовать критерий и описание). Сохранить через `tasking_ux_save_baseline` (без `allow_stale_server`) только из fresh finished runs с фактически достигнутыми критериями; проверить `report.goal_achieved=true` в обновлённых `.json` и прогнать `tasking_ux_replay`/`tasking_ux_compare` (`goal=true`, критерии `same`, `regressed`/`new` пусты). Изменения `.tasking` закоммитить (или проверить авто-коммит сервера), дерево чистое; ID отчётов и причины решений по критериям записать в `result`.

<!-- tasking-decompose:fingerprint=b85a0f6d7fb17236268c24306574782be63c86a0818fc34634078291ef205517:index=2 -->
