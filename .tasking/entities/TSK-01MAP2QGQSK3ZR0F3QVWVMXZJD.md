---
schema: 1
id: TSK-01MAP2QGQSK3ZR0F3QVWVMXZJD
kind: task
title: Перезаписать baseline create-first-task после фиксов dropdown-подсветки и completion result
priority: 30
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
created_at: 2026-12-25T07:47:58.841329441Z
updated_at: 2026-12-25T07:47:58.841329441Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Проблема

Единственный существующий baseline `.tasking/ux/baselines/create-first-task` записан 2026-12-24 из отчёта RPT-01MAM4RT0A8SWWVKHE3KVQ81PF (persona newcomer, сценарий v3, fixture v1, rules v1). После его записи в TUI вошли фиксы, изменяющие зафиксированное в baseline поведение:

- 4974f37 fix(tui): mark highlighted drop-down option (2026-12-24 21:34 MSK) — устраняет находку FND-000001 этого baseline (стрелки в открытом списке Kind не давали наблюдаемого изменения).
- c01ef71 fix: require and edit leaf completion results (2026-12-24 22:26 MSK) — меняет поведение complete/result на листьях иерархии.

Replay/compare этого baseline против текущего TUI будут давать ложные расхождения: baseline описывает поведение до фиксов.

## Что сделать

- Прогнать сценарий create-first-task (persona newcomer, 120x40) через tasking_ux_start/action/observe/finish на текущем коде.
- Убедиться, что находка FND-000001 больше не воспроизводится и поведение complete/result соответствует c01ef71.
- Сохранить новый baseline через tasking_ux_save_baseline (заменив прежний); закоммитить обновлённые .tasking/ux/baselines/create-first-task.{json,md}.
- Если появятся новые находки — завести баги по иерархии (bug под task) и зафиксировать их в отчёте.

## Проверки

tasking_ux_replay нового baseline проходит без несовместимости версий; tasking_ux_compare старого и нового отчётов показывает ожидаемые различия только в затронутых фиксами местах.
