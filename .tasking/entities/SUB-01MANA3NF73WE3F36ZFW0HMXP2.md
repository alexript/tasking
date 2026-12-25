---
schema: 1
id: SUB-01MANA3NF73WE3F36ZFW0HMXP2
kind: subtask
title: Проверить доменные правила регрессионных планов
priority: 800
parent: TSK-01MA4VD07N0VSTKYJ6V8QHGJ0G
result: Добавлены табличные проверки всех допустимых и запрещённых kind цели, пустого набора cases, пустого ID case и неизменности порядка после ошибочного reorder. В service покрыт запрет цели под удалённым родителем и отсутствие partial writes. Полный go test ./..., go vet ./... и go build . прошли. Коммит 258ccf2.
created_at: 2026-12-25T00:37:42.503351Z
updated_at: 2026-12-25T00:44:30.89163Z
completed_at: 2026-12-25T00:44:30.89163Z
reopened_at: null
deleted_at: null
---

Покрыть допустимые kind и запрещённые parents, duplicate/empty cases и стабильные ID при reorder.

<!-- tasking-decompose:fingerprint=6ea91cd8ad47619b4529e5b1ce8651908751ba3fd85269150ac62e383b925a61:index=0 -->
