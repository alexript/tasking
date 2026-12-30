---
schema: 1
id: SUB-01MB40HVQSJ4AGHQ57857W90GG
kind: subtask
title: Обновить baselines find-and-edit-task и move-entity из свежих goal=true прогонов
priority: 30
parent: TSK-01MB12XTQVZ7E9VKVX0SX0C1JN
depends_on:
    - SUB-01MB40HVQSJ4AGHQ57850NHQT2
created_at: 2026-12-30T17:39:18.393980316Z
updated_at: 2026-12-30T17:39:18.393980316Z
completed_at: null
reopened_at: null
deleted_at: null
---

Обновить два baseline (`find-and-edit-task` и `move-entity`) на свежем MCP с `tasking_server_info` `server_stale=false` (если `server_stale=true` после завершения предыдущей подзадачи — пересобрать `GOBIN=/home/alexript/go/bin go install .` и `go build -o ~/bin/tasking .` и перезапустить MCP по AGENTS.md). Текущие baseline-файлы перезаписаны цепочками replay-of-replay и имеют `report.goal_achieved=false` (`find-and-edit-task` `preview_follows_result`, `move-entity` `target_task_option`). Требуется НЕ очередной многоступенчатый replay цепочки, а чистые fresh finished runs по сценарию (интерактивные UX-сессии `tasking_ux_start` с `locale: "en-US"` + действия по шагам цели сценария — избегать цепочек replay-of-replay, см. открытый баг `BUG-01MB40FK2KH0WSXKYFD9MH79QQ`; учитывать известные открытые утечки `BUG-01MB0C599W5YERD9AZQXWB85X9` групп и `BUG-01MB3KN88G31NB6SRGW8FRW35K` конфига в UX — `~/.config/tasking/config.yaml` НЕ менять). Для `find-and-edit-task`: после фикса `containsCompact` из подзадачи 0 `preview_follows_result` матчится по `search.preview`; обеспечить в маршруте также реальное прохождение остальных критериев (`escape_restores_query_focus`, `query_enter_opens_result` — Enter из `search.query` открывает задачу, `keyboard_result_opens_branch`, `mouse_result_opens_branch` — клик именно по строке результатов, не по центру контейнера, `edited_title`, `completed_task`, `tree_priority_column`). Для `move-entity`: вместо слепых `Down`×2 в dropdown родителя выбирать нужную опцию по тексту/проверке текущего `value` так, чтобы субтаск и баг реально переносились в `Target task` (тогда `entity-form.parent` `value` содержит `Target task` и критерий `target_task_option` достигается честно — проверено на старом хорошем отчёте `RPT-01MAPQ0V...`, где шаги 34/46 имели `Target task`); в дереве раскрывать целевые ветки, чтобы `main.entities` `Text` содержал `Movable task`/`Movable subtask`/`Movable bug` для критериев `task_moved`/`subtask_moved`/`bug_moved`; отмена с Esc тоже проверена. Завершать интерактивные сессии через `tasking_ux_finish` и проверять в сохранённом отчёте, что ВСЕ критерии `achieved=true` и `goal_achieved=true` (не полагаться слепо на переданный `goal_achieved` — см. `BUG-01MB40FKJRE872NZH0VEKZYDYV`). Сохранять через `tasking_ux_save_baseline` без `allow_stale_server` из fresh finished run (проверить, что `report.goal_achieved` нового baseline стал true, а `source_report_id` — свежий чистый прогон, не цепочка). Затем для каждого из двух обновлённых baselines выполнить `tasking_ux_replay` и `tasking_ux_compare`: `goal_achieved=true` (и `source_goal_achieved=true`), все критерии `current_achieved` и `same`, `regressed`/`new` пусты. Если критерий сценария принципиально неверен — корректировать YAML сценария согласованно с его описанием/goal (версию/пин-версии учитывать, при bump версии сценария старый replay учитывать и записать в result). Закоммитить изменения `.tasking` если сервер их не закоммитил сам, оставить дерево чистым и записать в `result` ID свежих отчётов и результаты replay/compare.

<!-- tasking-decompose:fingerprint=b85a0f6d7fb17236268c24306574782be63c86a0818fc34634078291ef205517:index=1 -->
