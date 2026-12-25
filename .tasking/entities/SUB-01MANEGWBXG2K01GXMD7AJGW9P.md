---
schema: 1
id: SUB-01MANEGWBXG2K01GXMD7AJGW9P
kind: subtask
title: Проверить TUI пользовательской группировки
priority: 780
parent: TSK-01MA4X8HF2A7Z7ZH80BGT480TS
depends_on:
    - SUB-01MANEGWBXR47RF2J811M9SA7C
result: 'Добавлен SimulationScreen-сценарий assignment с resize 120x40→80x24: форма, выбранный Research, выбранный эпик и фокус сохраняются, mouse Save применяет membership, restart восстанавливает выбор и expanded group. Клавиатура, mouse save/cancel, create/delete/restore, навигация и persistence дополнительно покрыты существующими TUI-тестами. Полный go test ./..., go vet ./... и go build . прошли. Коммит e57a2ac.'
created_at: 2026-12-25T01:54:49.8534068Z
updated_at: 2026-12-25T02:16:44.4944534Z
completed_at: 2026-12-25T02:16:44.4944534Z
reopened_at: null
deleted_at: null
---

Через tcell.SimulationScreen покрыть клавиатуру, мышь, навигацию, 120x40/80x24, resize и restart.

<!-- tasking-decompose:fingerprint=01aaf7eeb530e380d949f7d50066ef37849c59f31e58644551c5a2f82bb8e97a:index=2 -->
