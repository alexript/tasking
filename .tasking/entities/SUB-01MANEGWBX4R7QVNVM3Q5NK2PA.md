---
schema: 1
id: SUB-01MANEGWBX4R7QVNVM3Q5NK2PA
kind: subtask
title: Проверить state и service пользовательской группировки
priority: 800
parent: TSK-01MA4X8HF2A7Z7ZH80BGT480TS
result: Дополнены service-проверки default ungrouped и пустых групп без memberships. Подтверждены пути групп и per-project memberships в XDG_STATE_HOME/tasking/groups, отсутствие user state в проектном .tasking и неизменность версии эпика после assign/move. Существующие state/service тесты покрывают CRUD, duplicate names, tombstones и CAS. Полный go test ./..., go vet ./... и go build . прошли. Коммит 922b82b.
created_at: 2026-12-25T01:54:49.8534068Z
updated_at: 2026-12-25T02:03:20.7326392Z
completed_at: 2026-12-25T02:03:20.7326392Z
reopened_at: null
deleted_at: null
---

Покрыть default ungrouped, create/rename/delete/restore, пустые группы, duplicate names и границу XDG user state.

<!-- tasking-decompose:fingerprint=01aaf7eeb530e380d949f7d50066ef37849c59f31e58644551c5a2f82bb8e97a:index=0 -->
