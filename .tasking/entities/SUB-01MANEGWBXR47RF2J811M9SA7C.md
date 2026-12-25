---
schema: 1
id: SUB-01MANEGWBXR47RF2J811M9SA7C
kind: subtask
title: Проверить перемещения и concurrency группировки
priority: 790
parent: TSK-01MA4X8HF2A7Z7ZH80BGT480TS
depends_on:
    - SUB-01MANEGWBX4R7QVNVM3Q5NK2PA
result: 'Добавлен цикл assign→move→move back→unassign с побайтовым сравнением entity Markdown, неизменной версией и корректной tombstone-историей. Concurrency проверен 8 параллельными MoveEpic для двух эпиков через два Service: активна ровно одна membership на эпик, сущности не потеряны, storage валиден. Два проекта и удаление эпика уже покрыты существующими multi-project тестами. Целевые тесты прошли 5 раз; полный go test ./..., go vet ./... и go build . прошли. Коммит b7dd7a3.'
created_at: 2026-12-25T01:54:49.8534068Z
updated_at: 2026-12-25T02:10:17.3559858Z
completed_at: 2026-12-25T02:10:17.3559858Z
reopened_at: null
deleted_at: null
---

Покрыть move между группами и обратно, удаление эпика, параллельных writers без потери сущностей, fixtures двух проектов и неизменность entity Markdown.

<!-- tasking-decompose:fingerprint=01aaf7eeb530e380d949f7d50066ef37849c59f31e58644551c5a2f82bb8e97a:index=1 -->
