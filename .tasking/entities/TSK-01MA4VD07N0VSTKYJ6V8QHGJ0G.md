---
schema: 1
id: TSK-01MA4VD07N0VSTKYJ6V8QHGJ0G
kind: task
title: Доменные и storage-тесты регрессионных планов
priority: 800
parent: STO-01MA4V97N97WKPB94X0J9DTBBE
created_at: 2026-12-18T15:12:48.885756056Z
updated_at: 2026-12-25T01:03:34.7131111Z
completed_at: 2026-12-25T01:03:34.7131111Z
reopened_at: null
deleted_at: null
---

Покрыть все kind и запрещённые parents, duplicate/empty cases, stable IDs при reorder, strict front matter, soft delete/restore, optimistic conflicts, atomic failure, reload/rebuild и parallel RecordRun. Проверить неизменные старые run digests, корректные counts для всех outcomes, отсутствие влияния на readiness/PickWork и ChangeSet для Git auto-commit.
