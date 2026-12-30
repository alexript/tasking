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
created_at: 2026-12-30T17:39:18.393980316Z
updated_at: 2026-12-30T17:39:18.393980316Z
completed_at: null
reopened_at: null
deleted_at: null
---

Провести финальную проверку родительской задачи `TSK-01MB12XTQVZ7E9VKVX0SX0C1JN`: (1) прочитать все `.tasking/ux/baselines/*.json` и убедиться, что `report.goal_achieved == true` у КАЖДОГО baseline (полный список ранее падавших — `find-and-edit-task`, `move-entity`, `delete-confirm-cancel`, `trash-restore` — должен быть пуст); дополнительно проверить, что в `report.criteria` сохранённых baseline нет `achieved: false` (если где-то `goal=true` при failed критерии из-за старого поведения `ux_finish` — перечислить и по возможности привести к честному `goal=true`, либо явно перечислить в `result` с ID и ссылкой на открытый `BUG-01MB40FKJRE872NZH0VEKZYDYV`, если это чужая отдельная область). (2) Прогнать на `server_stale=false` MCP `tasking_ux_replay` и `tasking_ux_compare` для четырёх перезаписанных baselines (и повторно если в ходе аудита что-то менялось): `goal_achieved=true`, критерии `same`, без `regressed`/`new`. (3) `tasking_validate` через MCP (`valid: true`). (4) Если менялись YAML сценариев или Go-код — стандартные `gofmt`, `go test ./...`, `go vet ./...` (и `go test -race` для затронутых пакетов `internal/ux`/`internal/service`). (5) Убедиться, что `git status --short` чистый и все изменения закоммичены (коммит результата сделать при наличии незакоммиченного — не коммитить пустое, если все изменения уже зафиксированы сервером, и явно указать это в `result`). В `result` перечислить итоговые `source_report_id` и `report.id` для 4 baselines, число проверенных baseline-файлов, все ID заведённых/использованных багов и ссылки на коммиты. Если родитель `TSK-01MB12XTQVZ7E9VKVX0SX0C1JN` после завершения этой подзадачи остаётся с открытыми активными детьми — не закрывать его вручную, только записать итог в собственную подзадачу.

<!-- tasking-decompose:fingerprint=b85a0f6d7fb17236268c24306574782be63c86a0818fc34634078291ef205517:index=3 -->
