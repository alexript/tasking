---
schema: 1
id: BUG-01MA0K7C1KZ9VPEZNWTFZZCWWE
kind: bug
title: securePath fail-open при не-IsNotExist ошибке EvalSymlinks
priority: 35
parent: TSK-01MA0JZ29HFX9SR0NRSCY8JVDX
created_at: 2026-12-16T23:32:58.0352078Z
updated_at: 2026-12-17T10:43:26.412597401Z
completed_at: 2026-12-17T10:43:26.412597401Z
deleted_at: null
---

security.go:345-354: при ошибке EvalSymlinks, отличной от IsNotExist (например, отказ доступа на промежуточном каталоге), проверка симлинка пропускается (fail-open) и возвращается неразрешённый путь — путь может вести через симлинк вне корня проекта, обходя ограничение PLAN 8.2 «область файловых операций ограничивается корнем проекта». Остальные проверки fail-closed (nil-авторайзер security.go:322-327, тест security_test.go:44-47).
