---
schema: 1
id: SUB-01MAP6WXMNRAXP97BBPRM1BBR7
kind: subtask
title: Декомпозиция worktree_index.go и writeTree в internal/gitcommit
priority: 150
parent: TSK-01MAP1QS9E6TB2C3FWA4FKEVEN
created_at: 2026-12-25T09:00:50.197451559Z
updated_at: 2026-12-25T09:00:50.197451559Z
completed_at: null
reopened_at: null
deleted_at: null
---

## Что сделать

Разбить synchronizeCommittedIndexAttempt (92 строки, internal/gitcommit/worktree_index.go:86) и writeTree (82 строки, committer.go:212) на осмысленные подфункции с сохранением точного поведения. Один файл — один коммит.

## Проверки

gofmt, go test ./..., go vet ./..., go build .; gitcommit-тесты проходят.
