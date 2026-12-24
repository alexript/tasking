---
schema: 1
id: TSK-01MA4RPG4WHV7RSNXW2RGB55XT
kind: task
title: Concurrency и регрессионные тесты связей
priority: 800
parent: STO-01MA4RJVAM2KD4FRC6PYYXWC3D
created_at: 2026-12-18T14:25:34.364570124Z
updated_at: 2026-12-24T23:07:34.1716221Z
completed_at: 2026-12-24T23:07:34.1716221Z
reopened_at: null
deleted_at: null
---

Покрыть параллельные Link A→B/B→A и Link/Unlink, stale expected_version, external Markdown changes, reload/rebuild index и события watcher. Проверить отсутствие дубликатов и частичных записей, стабильность rename/move/delete/restore, а также неизменность depends_on, ready/blocked/done, completion и PickWork при любых related_to-операциях.
