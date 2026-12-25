---
schema: 1
id: SUB-01MANEGWBX9BD894M7RMSBDY5G
kind: subtask
title: Добавить UX-сценарии пользовательской группировки
priority: 770
parent: TSK-01MA4X8HF2A7Z7ZH80BGT480TS
depends_on:
    - SUB-01MANEGWBXG2K01GXMD7AJGW9P
result: Добавлены grouping-newcomer и grouping-experienced с двумя независимыми project fixtures. Сценарии описывают default Ungrouped, пустые группы, create/rename, keyboard/mouse assignment, move/restore, resize и restart с сохранением сущностей. Обе definition включены в проектный тест, проходят strict validation и StartUXDriver/Snapshot на 120x40 и 80x24. Полный go test ./..., go vet ./... и go build . прошли. Коммит bed00f8.
created_at: 2026-12-25T01:54:49.8534068Z
updated_at: 2026-12-25T02:25:20.6924687Z
completed_at: 2026-12-25T02:25:20.6924687Z
reopened_at: null
deleted_at: null
---

Добавить изолированные UX-сценарии для newcomer и experienced, включая два проекта и restart.

<!-- tasking-decompose:fingerprint=01aaf7eeb530e380d949f7d50066ef37849c59f31e58644551c5a2f82bb8e97a:index=3 -->
