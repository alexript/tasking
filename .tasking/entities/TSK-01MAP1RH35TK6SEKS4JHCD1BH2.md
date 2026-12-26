---
schema: 1
id: TSK-01MAP1RH35TK6SEKS4JHCD1BH2
kind: task
title: Общие helpers сборки бинаря и git-фикстур в тестах
priority: 60
parent: STO-01MAP1NY8WAV678BNGZP5DBJSE
created_at: 2026-12-25T07:31:03.397995846Z
updated_at: 2026-12-26T11:33:32.801782913Z
completed_at: 2026-12-26T11:33:32.801782913Z
reopened_at: null
deleted_at: null
---

## Проблема

В интеграционных тестах повторяется: (1) сборка тестового бинаря tasking[.exe] во временную директорию с runtime.GOOS-проверкой (internal/cli/main_test.go:40, internal/tui/regression_mcp_reload_test.go:118); (2) helpers открытия git-репозитория и чтения HEAD-коммита (repository.Head + CommitObject — дублируется минимум в трёх git-тестах, включая internal/cli/git_test.go:110,182 и internal/gitcommit/worktree_concurrent_test.go:141).

## Что сделать

- Вынести buildTestBinary(t) helper для cli/tui тестов.
- Вынести helpers для git-фикстур: openRepo(t, dir), headCommit(t, repo).
- Поместить в internal/testutil (новый внутренний пакет) или рядом с существующими тестовыми helpers.

## Проверки

go test ./..., go test -race ./...
