---
schema: 1
id: TSK-01MA4T7FGFA5TMGQH023XV7K64
kind: task
title: Оркестрация service write → Git commit
priority: 0
parent: STO-01MA4T5D5RK04NT5KRHFPA82QJ
created_at: 2026-12-18T14:52:19.343304094Z
updated_at: 2026-12-18T15:18:28.046662553Z
completed_at: null
deleted_at: null
---

Добавить общий декоратор записывающих service-операций, который получает от storage точный ChangeSet: operation, entities/documents/resources, added/modified/removed paths и canonical bytes. После успешного resource commit вызывает GitCommitter один раз для всего ChangeSet; read-only/no-op не создаёт коммитов, ошибки классифицируются отдельно от ошибок хранилища и не откатывают уже прочитанные сущности.
