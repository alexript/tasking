---
schema: 1
id: TSK-01MAVE75GNXQD2WH9VGZFW7KE2
kind: task
title: Сохранение с минимальными Git-диффами
priority: 20
parent: STO-01MARJC9CZNN10W20SC3XXQN35
depends_on:
    - TSK-01MAVE754N3M3V7VACQCWMD6N9
created_at: 2026-12-27T09:44:58.133942076Z
updated_at: 2026-12-27T09:46:36.41713018Z
completed_at: null
reopened_at: null
deleted_at: null
---

Сохранение пишет файл в том виде, как он в редакторе (LF, без переформатирования), чтобы Git-диффы оставались минимальными; проектные файлы пригодны для версионирования; атомарная запись temp+rename+fsync. Часть истории STO-01MARJC9CZNN10W20SC3XXQN35.
