---
schema: 1
id: SUB-01MANA3NF7KCKT1626XQR7ZSFA
kind: subtask
title: Проверить хранение регрессионных планов
priority: 790
parent: TSK-01MA4VD07N0VSTKYJ6V8QHGJ0G
depends_on:
    - SUB-01MANA3NF73WE3F36ZFW0HMXP2
result: 'Дополнены storage-тесты: канонический Markdown после round-trip, unknown fields и обязательные timestamps во front matter, ErrVersionConflict и неизменность файла при stale/invalid writes, полная перестройка и сортировка PlansByEntity/RunsByPlan без устаревших записей. Soft delete/restore и reload покрыты совместно с существующими domain/service/load тестами. Полный go test ./..., go vet ./... и go build . прошли. Коммит bcefc0e.'
created_at: 2026-12-25T00:37:42.503351Z
updated_at: 2026-12-25T00:50:51.2914244Z
completed_at: 2026-12-25T00:50:51.2914244Z
reopened_at: null
deleted_at: null
---

Покрыть strict front matter, canonical Markdown, soft delete/restore, optimistic conflicts, atomic failure и reload/rebuild.

<!-- tasking-decompose:fingerprint=6ea91cd8ad47619b4529e5b1ce8651908751ba3fd85269150ac62e383b925a61:index=1 -->
