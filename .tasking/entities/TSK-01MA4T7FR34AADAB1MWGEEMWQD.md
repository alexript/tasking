---
schema: 1
id: TSK-01MA4T7FR34AADAB1MWGEEMWQD
kind: task
title: Durable pending journal и восстановление коммитов
priority: 0
parent: STO-01MA4T5D5RK04NT5KRHFPA82QJ
created_at: 2026-12-18T14:52:19.587615697Z
updated_at: 2026-12-18T15:18:28.26763413Z
completed_at: null
deleted_at: null
---

Сохранять ChangeSet и rendered message в durable pending journal при Git failure с operation ID, resource digest, base HEAD и статусом committed/pending/conflict. Повторять на следующей записи/запуске без повторного resource mutation и дубликатов, выводить pending в diagnostics, позволять явный retry после исправления; журнал вне коммитимых ресурсов, успешные записи очищаются мягко/ротацией без purge пользовательских данных.
