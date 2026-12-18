---
schema: 1
id: TSK-01MA4T9Y14GWYF9YPVZ58WQ1FD
kind: task
title: Failure, recovery и race-тесты Git-записей
priority: 0
parent: STO-01MA4T5DD5ZAPN7D1TF2X29DHP
created_at: 2026-12-18T14:53:39.748400042Z
updated_at: 2026-12-18T23:01:56.34179254Z
completed_at: 2026-12-18T23:01:56.34179254Z
reopened_at: null
deleted_at: null
---

Моделировать отсутствие author config, невалидный template, read-only objects, externally moved HEAD, конкурентные service writes и сбой после resource commit. Проверять durable pending, retry без повторной записи сущности и дубликатов коммита, конфликт digest/base HEAD, порядок project/repository locks и завершение watcher/UI/MCP без зависаний под `go test -race`.
