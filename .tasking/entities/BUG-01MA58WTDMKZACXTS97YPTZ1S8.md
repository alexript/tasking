---
schema: 1
id: BUG-01MA58WTDMKZACXTS97YPTZ1S8
kind: bug
title: 'Windows: go-git удерживает commondir связанного worktree'
priority: 0
parent: TSK-01MA58WSR735ZXMC5GBBGMTCJ7
result: Чтение и подключение `commondir` выполняются без утечки дескриптора go-git. Тест связанного worktree и очистка временного каталога на Windows проходят.
created_at: 2026-12-18T19:08:38.7083324Z
updated_at: 2026-12-18T19:08:42.3060178Z
completed_at: 2026-12-18T19:08:42.3060178Z
deleted_at: null
---

## Проблема
В go-git v5.18.0 функция `dotGitCommonDirectory`, вызываемая при `EnableDotGitCommonDir`, открывает файл `commondir`, но не закрывает его. На Windows открытый дескриптор запрещает удаление файла, поэтому `TestDiscoverLinkedWorktree` падал при очистке `TempDir` с sharing violation.

## Исправление
В `internal/gitcommit/worktree.go` открытие репозитория выполняется без проблемной ветки `EnableDotGitCommonDir`. Содержимое `commondir` читается через `os.ReadFile`, который закрывает дескриптор. Затем common filesystem валидируется и подключается к repository filesystem через `dotgit.NewRepositoryFilesystem`; отсутствующий common root по-прежнему классифицируется как `ErrRepositoryIncomplete`.

## Проверка
`TestDiscoverLinkedWorktree` и весь пакет `internal/gitcommit` проходят, временный linked worktree удаляется без блокировки `commondir`.
