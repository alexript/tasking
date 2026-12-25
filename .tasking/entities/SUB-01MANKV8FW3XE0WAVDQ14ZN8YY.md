---
schema: 1
id: SUB-01MANKV8FW3XE0WAVDQ14ZN8YY
kind: subtask
title: Проверить product plan пользовательской группировки
priority: 900
parent: TSK-01MA4X8HHZ9Z4S7SBX284ZD5K7
result: 'Product plan дополнен моделью пользовательской группировки: GRP-ULID, глобальные определения и per-project membership по SHA-256 root в XDG, tombstones, default Ungrouped, CRUD/assign/move/unassign и мягкое delete/restore без перезаписи memberships. Зафиксированы отсутствие изменений entity Markdown/Git, state locking/CAS, events и restart. git diff --check прошёл. Коммит bf520b6.'
created_at: 2026-12-25T03:27:52.8285013Z
updated_at: 2026-12-25T03:29:16.4608566Z
completed_at: 2026-12-25T03:29:16.4608566Z
reopened_at: null
deleted_at: null
---

Дополнить plan моделью GRP, per-project membership и границей XDG user state вне проекта.

<!-- tasking-decompose:fingerprint=fc890770233e3a426c40d9ba083e8e53e5e4c8b4e2d73cb85c3c08b791d7169c:index=0 -->
