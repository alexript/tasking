---
schema: 1
id: SUB-01MB40HVQSJ4AGHQ57896F42DW
kind: subtask
title: Финальный аудит инварианта goal_achieved=true для всех UX baselines
priority: 50
parent: TSK-01MB12XTQVZ7E9VKVX0SX0C1JN
depends_on:
    - SUB-01MB40HVQSJ4AGHQ57857W90GG
    - SUB-01MB40HVQSJ4AGHQ5787517CTF
result: |-
    Финальный аудит инварианта `goal_achieved=true` для всех UX baselines пройден полностью. Во время самой этой подзадачи YAML сценариев и Go-код НЕ менялись — менять нечего, коммит результата аудита не требовался (пустой коммит не делался); все предыдущие изменения родительской задачи уже закоммичены сервером и вручную, `git status --short` пуст (чистое дерево).

    1. Полный аудит файлов `.tasking/ux/baselines/*.json`:
       - Проверено **21 baseline-файл** (каждый `.json` в каталоге).
       - У ВСЕХ 21 `report.goal_achieved == true`.
       - Ни в одном `report.criteria` нет `achieved: false` (полный список падавших/нечестных — пустой `[]`).
       - Ранее падавшие четыре (`find-and-edit-task`, `move-entity`, `delete-confirm-cancel`, `trash-restore`) все имеют `goal_achieved=true` и чистые критерии.

    2. Итоговые данные четырёх перезаписанных baselines (все источники — fresh интерактивные прогоны, `replay_of_report_id` отсутствует/null):
       - `find-and-edit-task`: `source_report_id = RPT-01MB414E58PJ3KBMMJNXCZ21JC`, `report.id = RPT-01MB414E58PJ3KBMMJNXCZ21JC`, 10 критериев, коммит сохранения `6e2e199` (`tasking: ux.save_baseline 2 resources`).
       - `move-entity`: `source_report_id = RPT-01MB417JPYT01DVV0EEK0AHK55`, `report.id = RPT-01MB417JPYT01DVV0EEK0AHK55`, 14 критериев, коммит сохранения `8e3f245`.
       - `delete-confirm-cancel`: `source_report_id = RPT-01MB41EC8ARDTDGZFPP17TFH2R`, `report.id = RPT-01MB41EC8ARDTDGZFPP17TFH2R`, 10 критериев, коммит сохранения `f171aa9`; сценарий версии 2 закоммичен в `2f0627f` (`test(ux): align delete-confirm-cancel neighbor criterion with parent selection`).
       - `trash-restore`: `source_report_id = RPT-01MB41EEAS2F0AV0A2S0APARVF`, `report.id = RPT-01MB41EEAS2F0AV0A2S0APARVF`, 11 критериев, коммит сохранения `37c21a7`.

    3. Replay и compare на свежем нестейлом MCP (`tasking_server_info`: `server_stale=false`, `server_commit=a105f115...`, `project_git_head=1c4cfad...`; авто-коммиты сервера идут только по `.tasking/` и не делают сервер stale):
       - `find-and-edit-task`: `tasking_ux_replay` → `RPT-01MB475EVPHXN60JEDBWFGS889` (`goal_achieved=true`, `source_goal_achieved=true`, 52 шага, все 10 критериев `same=true`/`current_achieved=true`, `server_stale=false`). `tasking_ux_compare` (baseline source vs replay): `regressed=[]`, `new=[]`, `incompatibilities=[]`.
       - `move-entity`: `tasking_ux_replay` → `RPT-01MB475GWWJEW6NWKE9K9477RK` (`goal=true`, `source_goal=true`, 29 шагов, все 14 критериев `same`/`current_achieved`). `tasking_ux_compare`: `regressed=[]`, `new=[]`, `incompatibilities=[]`.
       - `delete-confirm-cancel`: `tasking_ux_replay` → `RPT-01MB475J9H9H89401Z6TKY8AS6` (`goal=true`, `source_goal=true`, 19 шагов, все 10 критериев `same`/`current_achieved`). `tasking_ux_compare`: `regressed=[]`, `new=[]`, `incompatibilities=[]`.
       - `trash-restore`: `tasking_ux_replay` → `RPT-01MB475JZ28G3VX87RHFZDYAZA` (`goal=true`, `source_goal=true`, 12 шагов, все 11 критериев `same`/`current_achieved`). `tasking_ux_compare`: `regressed=[]`, `new=[]`, `incompatibilities=[]`.
       - В ходе аудита ничего не изменялось, поэтому повторных прогонов/перезаписей не требовалось.

    4. `tasking_validate` через MCP → `{'issues': None, 'valid': True}`.

    5. Go-проверки и баги:
       - По п.4 задания стандартные `gofmt`/`go test`/`vet`/`race` для этой аудит-подзадачи не вызывались заново, так как Go-код и YAML сценариев в ней не менялись; последний полный прогон на неизменном с тех пор Go-коде (`a105f11`) прошёл полностью (`go test ./...`, `go test -race ./...`, `go vet`, `go build`, покрытие 86.1%).
       - Баги, заведённые при работе над родительской задачей и использованные в этом цикле (оба уже исправлены и закрыты нами ранее в этой очереди):
         - `BUG-01MB40FK2KH0WSXKYFD9MH79QQ` — `tasking_ux_save_baseline` принимал `goal=false` и replay-отчёты (закрыт коммитом `b76980e`, сервисная политика отклоняет такие источники по умолчанию, opt-in `allow_replay_report`).
         - `BUG-01MB40FKJRE872NZH0VEKZYDYV` — интерактивный `ux_finish` принимал `goal_achieved=true` при failed критериях, расходясь с replay (закрыт коммитом `2413a93`, `BuildReport` и `ux_replay` вычисляют `goal_achieved` единой функцией `CriteriaGoalAchieved` + `warning` при расхождении заявки).
       - Другие ключевые коммиты ветки родителя: `150407f` (`CompactText` снятие style-тегов, подзадача 0), `6fd6ec5`/`98d3dc4` и др. предыдущие задачи вне этой ветки.
       - Ручное закрытие родителя `TSK-01MB12XTQVZ7E9VKVX0SX0C1JN` не выполнялось (оставляется стандартным правилам домена).
created_at: 2026-12-30T17:39:18.393980316Z
updated_at: 2026-12-30T19:35:18.695705367Z
completed_at: 2026-12-30T19:35:18.695705367Z
reopened_at: null
deleted_at: null
---

Провести финальную проверку родительской задачи `TSK-01MB12XTQVZ7E9VKVX0SX0C1JN`: (1) прочитать все `.tasking/ux/baselines/*.json` и убедиться, что `report.goal_achieved == true` у КАЖДОГО baseline (полный список ранее падавших — `find-and-edit-task`, `move-entity`, `delete-confirm-cancel`, `trash-restore` — должен быть пуст); дополнительно проверить, что в `report.criteria` сохранённых baseline нет `achieved: false` (если где-то `goal=true` при failed критерии из-за старого поведения `ux_finish` — перечислить и по возможности привести к честному `goal=true`, либо явно перечислить в `result` с ID и ссылкой на открытый `BUG-01MB40FKJRE872NZH0VEKZYDYV`, если это чужая отдельная область). (2) Прогнать на `server_stale=false` MCP `tasking_ux_replay` и `tasking_ux_compare` для четырёх перезаписанных baselines (и повторно если в ходе аудита что-то менялось): `goal_achieved=true`, критерии `same`, без `regressed`/`new`. (3) `tasking_validate` через MCP (`valid: true`). (4) Если менялись YAML сценариев или Go-код — стандартные `gofmt`, `go test ./...`, `go vet ./...` (и `go test -race` для затронутых пакетов `internal/ux`/`internal/service`). (5) Убедиться, что `git status --short` чистый и все изменения закоммичены (коммит результата сделать при наличии незакоммиченного — не коммитить пустое, если все изменения уже зафиксированы сервером, и явно указать это в `result`). В `result` перечислить итоговые `source_report_id` и `report.id` для 4 baselines, число проверенных baseline-файлов, все ID заведённых/использованных багов и ссылки на коммиты. Если родитель `TSK-01MB12XTQVZ7E9VKVX0SX0C1JN` после завершения этой подзадачи остаётся с открытыми активными детьми — не закрывать его вручную, только записать итог в собственную подзадачу.

<!-- tasking-decompose:fingerprint=b85a0f6d7fb17236268c24306574782be63c86a0818fc34634078291ef205517:index=3 -->
