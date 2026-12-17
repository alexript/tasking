---
schema: 1
id: TSK-01MA0JZ29HFX9SR0NRSCY8JVDX
kind: task
title: Устранить fail-open в securePath при ошибках EvalSymlinks
priority: 35
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:25.9056065Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

internal/acpclient/security.go:345-354: при ошибке EvalSymlinks, отличной от IsNotExist, проверка симлинка пропускается (fail-open) и возвращается неразрешённый путь, который может вести через симлинк вне корня проекта. Остальные проверки fail-closed (nil-авторайзер — security.go:322-327, тест security_test.go:44-47). Изменить на отказ при любой ошибке, кроме IsNotExist; добавить тест с битым/недоступным симлинком.
