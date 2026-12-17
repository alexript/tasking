---
schema: 1
id: TSK-01MA0JZCZNNS5NTRQX55D91ZMQ
kind: task
title: Уточнить описание tool tasking_complete
priority: 40
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:36.8536448Z
updated_at: 2026-12-17T11:00:05.176771877Z
completed_at: 2026-12-17T11:00:05.176771877Z
deleted_at: null
---

PLAN 2.5: задача без активных потомков завершается вручную; tasking_complete применим не только к листовым сущностям. internal/mcpserver/write_tools.go:50 содержит описание "Complete a leaf entity" — поведение корректно, но описание вводит агента в заблуждение и может привести к лишним обходам иерархии. Уточнить описание (leaf или задача без активных потомков), сверить описания всех tools с PLAN 7.2.
