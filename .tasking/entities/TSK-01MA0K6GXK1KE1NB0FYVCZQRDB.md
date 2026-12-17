---
schema: 1
id: TSK-01MA0K6GXK1KE1NB0FYVCZQRDB
kind: task
title: Проверять CanHaveDependencies в RemoveDependencies
priority: 45
parent: STO-01MA0JS0HMXS1A6CCWCXNXVNJ4
created_at: 2026-12-16T23:32:30.2594756Z
updated_at: 2026-12-17T11:50:27.447406641Z
completed_at: 2026-12-17T11:50:27.447406641Z
deleted_at: null
---

domain/dependencies.go:65-86 RemoveDependencies не проверяет CanHaveDependencies, тогда как Set/Add проверяют (dependencies.go:21-23). Несимметричность доменного API: эпик/история могла бы пройти путь удаления зависимостей. Через сервис практически недостижимо (invalid_dependency отвергается reloadForWrite), чисто консистентность. Добавить проверку и тест.
