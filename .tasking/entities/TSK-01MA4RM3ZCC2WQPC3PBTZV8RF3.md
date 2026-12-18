---
schema: 1
id: TSK-01MA4RM3ZCC2WQPC3PBTZV8RF3
kind: task
title: Service LinkRelated, Related и UnlinkRelated
priority: 200
parent: STO-01MA4RJTS3MTK7MBNKYRBBKZN6
created_at: 2026-12-18T14:24:16.364801355Z
updated_at: 2026-12-18T15:19:08.507201288Z
completed_at: null
deleted_at: null
---

Реализовать операции общего application service с expected_version, project lock, атомарной записью и детерминированными событиями watcher. Link возвращает created=false для существующей пары, Unlink — removed=false для отсутствующей; Related читает оба направления. Переименование/move сохраняет ID и связи, delete/restore не порождает дубликатов.
