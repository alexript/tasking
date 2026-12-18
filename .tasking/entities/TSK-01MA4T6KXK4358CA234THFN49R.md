---
schema: 1
id: TSK-01MA4T6KXK4358CA234THFN49R
kind: task
title: Подключить go-git и ввести GitCommitter interface
priority: 0
parent: STO-01MA4T5D458B7N52ZSZKFSDT3A
result: 'Добавлена совместимая с Go 1.25.6 зависимость `github.com/go-git/go-git/v5 v5.18.0`; существующие версии зависимостей не изменены. В `internal/domain/commit.go` введены независимый от go-git интерфейс `Committer` и типизированные `CommitRequest`, `CommitResult`, изменения файлов и подписи. В `internal/testutil` добавлен потокобезопасный fake с защитным копированием запросов. В `internal/gitcommit` реализован go-git adapter: создаёт blob/tree/commit objects, поддерживает initial и detached HEAD, проверяет expected HEAD и не использует пользовательские index/worktree. Тесты на реальных временных репозиториях проверяют создание/изменение/удаление файлов, родителей и метаданные коммита, идемпотентность, конфликт HEAD, отклонение неверных запросов и сохранность staged/unstaged изменений. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; покрытие 84.5% при минимуме 60%.'
created_at: 2026-12-18T14:51:51.091903158Z
updated_at: 2026-12-18T16:14:59.464051944Z
completed_at: 2026-12-18T16:14:59.464051944Z
deleted_at: null
---

Добавить совместимую закреплённую версию `github.com/go-git/go-git` в go.mod/go.sum без замены существующих зависимостей. Реализовать узкий интерфейс Committer с typed CommitRequest/Result, fake для domain/service-тестов и go-git adapter в interface-слое; domain не импортирует go-git и не зависит от Git.
