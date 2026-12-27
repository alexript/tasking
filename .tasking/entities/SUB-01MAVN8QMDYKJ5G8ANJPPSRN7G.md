---
schema: 1
id: SUB-01MAVN8QMDYKJ5G8ANJPPSRN7G
kind: subtask
title: Сервисные операции записи личного слоя логики
priority: 10
parent: TSK-01MAVE0VDNVZ6F961Q8NNYK5S2
created_at: 2026-12-27T11:48:09.485197197Z
updated_at: 2026-12-27T11:48:09.485197197Z
completed_at: null
reopened_at: null
deleted_at: null
---

Write-API общего application service для личного слоя логики: сохранение содержимого файла личного слоя (XDG config dir tasking/logic, атомарная запись temp+rename+fsync по образцу internal/storage/atomic.go), копирование файла из base/project слоя в личный слой как стартовая точка (отказ при конфликте имён с объяснением), явный отказ операций записи для base-слоя (только чтение). Проектный слой на этом этапе только чтение. После записи слои перечитываются (для будущей перезагрузки движка). Тесты: save/create/overwrite, конфликт копирования, отказ base, детерминированное содержимое файла. Часть задачи TSK-01MAVE0VDNVZ6F961Q8NNYK5S2.
