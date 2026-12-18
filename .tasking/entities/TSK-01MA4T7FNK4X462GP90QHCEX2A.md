---
schema: 1
id: TSK-01MA4T7FNK4X462GP90QHCEX2A
kind: task
title: HEAD/ref concurrency и границы репозитория
priority: 0
parent: STO-01MA4T5D5RK04NT5KRHFPA82QJ
created_at: 2026-12-18T14:52:19.507955694Z
updated_at: 2026-12-18T15:18:28.198873131Z
completed_at: null
deleted_at: null
---

Сериализовать Tasking Git-записи отдельным repository lock с зафиксированным порядком относительно project lock. Поддержать initial/unborn branch и detached HEAD, ожидать прежний HEAD при ref update, останавливаться на externally moved HEAD без force/reset/rebase; повтор после conflict строится на актуальном HEAD и сохраняет пользовательские коммиты.
