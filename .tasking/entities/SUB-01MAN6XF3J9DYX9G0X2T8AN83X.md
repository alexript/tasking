---
schema: 1
id: SUB-01MAN6XF3J9DYX9G0X2T8AN83X
kind: subtask
title: Проверить rollback и invariants декомпозиции
priority: 800
parent: TSK-01MA4SS7F4VC4XV54JC2Q18C9V
depends_on:
    - SUB-01MAN6XF3JK5DQQWPQ101E8SB5
result: Добавлен регрессионный тест повторного apply и stale expected_version после внешнего изменения родителя. До и после операций сравниваются сущности storage, дерево, зависимости, readiness и pick_work; отдельно проверяется отсутствие частично созданной Second и валидность проекта. Полный go test ./..., go vet ./... и go build . прошли. Коммит 24b30d2.
created_at: 2026-12-24T23:41:53.6508141Z
updated_at: 2026-12-25T00:36:18.2424088Z
completed_at: 2026-12-25T00:36:18.2424088Z
reopened_at: null
deleted_at: null
---

Покрыть отсутствие partial writes/rollback и неизменность дерева, зависимостей, readiness и PickWork при ошибках и повторном apply.

<!-- tasking-decompose:fingerprint=1a3b6eaf95202d9514ace53195130b902cb6a5bc83a0103e03350cfb7a367001:index=2 -->
