---
schema: 1
id: TSK-01MA4X6P7KPVYZ6DQMBYDP9ZPR
kind: task
title: Модель пользовательских групп и memberships
priority: 100
parent: STO-01MA4X5AYB5T9ZC8C81MM5MP0X
result: |-
    Реализована модель пользовательских групп (коммит 7f1e098) в internal/state/groups.go.

    ## Типы
    - UserEpicGroup: GroupID (GRP-<ULID>), Name, Position, CreatedAt/UpdatedAt, DeletedAt (*time.Time, мягкий tombstone).
    - EpicGroupMembership: ProjectHash (SHA-256 hex пути проекта), EpicID (domain.ID), GroupID, DeletedAt. По умолчанию membership отсутствует; группа не трогает parent/domain state эпиков.

    ## Валидация
    - ParseGroupID: строгий ulid.ParseStrict после префикса GRP-; NewGroupID генерирует уникальные ULID.
    - Имя: валидный UTF-8, без ведущих/замыкающих пробелов, без \n\r\t\x00 и управляющих символов Unicode, ≤100 рун.
    - NormalizeGroupName схлопывает пробельные серии; GroupKey даёт ключ уникальности (lowercase нормализованного имени).
    - Membership: хеш 64 hex; EpicID обязан быть сущностью вида epic (domain.IDKind), task/story и неизвестные ID отклоняются; GroupID строго валиден.
    - DecodeUserEpicGroup/DecodeEpicGroupMembership: строгий JSON (duplicate keys, unknown fields, trailing data) + доменная валидация; tombstone-поля декодируются.
    - Timestamps: created_at обязателен, updated_at/deleted_at не раньше created_at.

    ## Проверки
    Тесты internal/state/groups_test.go: round trip ID, дубликаты генерации, все ветки валидации имени/группы/membership, нормализация, хеш проекта, строгие декодеры. gofmt, go vet, go build, go test -race ./internal/state, go test ./... — без ошибок. YAML/JSON-файлы и atomic write в XDG state — следующая задача story (Атомарное XDG-хранилище группировки); существование эпика проверяется на уровне service.
created_at: 2026-12-18T15:44:19.187159682Z
updated_at: 2026-12-21T11:29:38.292792168Z
completed_at: 2026-12-21T11:29:38.292792168Z
reopened_at: null
deleted_at: null
---

Ввести UserEpicGroup с GRP-ID, уникальным нормализованным именем, position и timestamps, а также EpicGroupMembership с project hash, Epic ID, Group ID и deleted_at. По умолчанию membership отсутствует; разрешены только существующие epic, группа не меняет parent/domain state. Предусмотреть строгую валидацию Unicode-имён, duplicate IDs, ссылок и неизвестных полей.
