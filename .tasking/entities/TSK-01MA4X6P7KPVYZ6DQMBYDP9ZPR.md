---
schema: 1
id: TSK-01MA4X6P7KPVYZ6DQMBYDP9ZPR
kind: task
title: Модель пользовательских групп и memberships
priority: 100
parent: STO-01MA4X5AYB5T9ZC8C81MM5MP0X
created_at: 2026-12-18T15:44:19.187159682Z
updated_at: 2026-12-18T15:44:19.187159682Z
completed_at: null
deleted_at: null
---

Ввести UserEpicGroup с GRP-ID, уникальным нормализованным именем, position и timestamps, а также EpicGroupMembership с project hash, Epic ID, Group ID и deleted_at. По умолчанию membership отсутствует; разрешены только существующие epic, группа не меняет parent/domain state. Предусмотреть строгую валидацию Unicode-имён, duplicate IDs, ссылок и неизвестных полей.
