---
schema: 1
id: TSK-01MAP2QGQSK3ZR0F3QVWVMXZJD
kind: task
title: Перезаписать baseline create-first-task после фиксов dropdown-подсветки и completion result
priority: 30
parent: STO-01MAP2PKZFNPBYYS74VSK9Q2MV
result: 'Сценарий create-first-task (persona newcomer, 120x40) прогнан на текущем коде: сессия UXS-01MAP9H2VTP1KQAAEH50X1HA8Z, отчёт RPT-01MAP9H2VTP1KQAAEH50X1HA8Z, 35 шагов, 13/13 критериев, цель достигнута. FND-000001 не воспроизвелась: в открытом списке Kind маркер «>» наблюдаемо переместился с subtask на bug после Down (шаги 30-31, фикс 4974f37 подтверждён); complete/result на листьях не нарушено. Новых находок нет (2 rule-finding selector_without_affordance — без изменений, rules v1). Новый baseline сохранён через tasking_ux_save_baseline (copy_snapshots, заменил прежний, авто-коммит cd9ab13 от MCP-сервера). Проверки: tasking_ux_replay нового baseline — 13/13 критериев, finished, без несовместимости версий; tasking_ux_compare старого (RPT-01MAM4RT0A8SWWVKHE3KVQ81PF) и нового отчётов — fixed: FND-000001; unchanged: 2 rule-находки; new/regressed: нет; deadlocks 1→0; шагов 55→35; несовместимостей нет. Новых багов заводить не потребовалось.'
created_at: 2026-12-25T07:47:58.841329441Z
updated_at: 2026-12-25T09:52:57.282709489Z
completed_at: 2026-12-25T09:52:57.282709489Z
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
