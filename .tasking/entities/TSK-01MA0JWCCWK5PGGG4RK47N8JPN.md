---
schema: 1
id: TSK-01MA0JWCCWK5PGGG4RK47N8JPN
kind: task
title: Поддержать проверку версии для Move и операций с зависимостями
priority: 30
parent: STO-01MA0JS0HMXS1A6CCWCXNXVNJ4
created_at: 2026-12-16T23:26:57.9482368Z
updated_at: 2026-12-17T08:57:02.139330503Z
completed_at: 2026-12-17T08:57:02.139330503Z
deleted_at: null
---

PLAN 6.2: при конфликте с внешним изменением пользователь видит ошибку и может повторно открыть форму. ExpectedVersion реализован только для Update (service.go:141-166, tui/forms.go:210-218); Move, SetDependencies/AddDependencies/RemoveDependencies, Complete/Reopen/Delete/Restore вызывают mutate(ctx, id, nil, …) без версии (service.go:168-232). Потери данных нет (внутренняя WriteEntityAtomic с версией под lock), но конфликт формы перемещения/зависимостей домердживается молча. Расширить сервисный API ExpectedVersion на все операции и передать его из соответствующих форм TUI, добавить тест конфликта.
