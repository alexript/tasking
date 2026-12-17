---
schema: 1
id: TSK-01MA0JWCAM57YV7ZZBF9GQ3G9H
kind: task
title: Запретить создание и перемещение под скрытого или завершённого родителя
priority: 26
parent: STO-01MA0JS0HMXS1A6CCWCXNXVNJ4
created_at: 2026-12-16T23:26:57.8762062Z
updated_at: 2026-12-17T08:48:23.06417535Z
completed_at: 2026-12-17T08:48:23.06417535Z
deleted_at: null
---

Service.Create/Move проверяют только тип родителя (ValidateParent, service.go:95/177, domain/entity.go:140-161). Допустимо создать потомка под удалённой (скрытой) или завершённой сущностью: под удалённым родителем ребёнок сразу невидим (IsHidden), под завершённым — источник противоречивого completed_at. Через TUI недостижимо (forms.go:252-260 фильтрует IsHidden), но MCP tasking_create/tasking_move с parent_id удалённой сущности проходит успешно. Требуется доменная или сервисная проверка IsHidden/IsDone родителя с понятной ошибкой в MCP (код, сообщение, ID), плюс тесты через MCP-клиент.
