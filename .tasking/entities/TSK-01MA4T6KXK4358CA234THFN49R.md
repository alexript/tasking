---
schema: 1
id: TSK-01MA4T6KXK4358CA234THFN49R
kind: task
title: Подключить go-git и ввести GitCommitter interface
priority: 0
parent: STO-01MA4T5D458B7N52ZSZKFSDT3A
created_at: 2026-12-18T14:51:51.091903158Z
updated_at: 2026-12-18T15:18:27.79100422Z
completed_at: null
deleted_at: null
---

Добавить совместимую закреплённую версию `github.com/go-git/go-git` в go.mod/go.sum без замены существующих зависимостей. Реализовать узкий интерфейс Committer с typed CommitRequest/Result, fake для domain/service-тестов и go-git adapter в interface-слое; domain не импортирует go-git и не зависит от Git.
