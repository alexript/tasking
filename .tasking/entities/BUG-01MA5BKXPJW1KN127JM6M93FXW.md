---
schema: 1
id: BUG-01MA5BKXPJW1KN127JM6M93FXW
kind: bug
title: Git auto-commit оставляет устаревший index после завершения сущности
priority: 0
parent: TSK-01MA4T9Y14GWYF9YPVZ58WQ1FD
result: 'WorktreeCommitter теперь синхронизирует clean committed paths с новым HEAD, устраняя ложный MM после auto-commit. Generic Committer сохраняет прежний no-index контракт. Repository mutex/flock и native Git index.lock приобретаются до commit и удерживаются через index sync; pre-existing lock/unsupported index возвращают typed ErrIndexUpdate без создания commit. Обновляются только new paths без index entry либо stage-0 entries, совпадающие со старым HEAD, при совпадении worktree с canonical bytes. Same-file staged, unmerged, other staged/unstaged/untracked и main index linked worktree сохраняются. Raw lossless validation допускает только v2/v3 без assume-valid/extended flags и extensions кроме TREE/EOIE; v4/REUC/UNTR/FSMonitor и др. остаются byte-identical с typed error. Index записывается атомарно с file-version CAS и platform stat metadata. Tree no-op не использует parent heuristic: намеренно staged parent version и MM сохраняются, stale state возвращает typed conflict без нового commit. Добавлены реальные git status тесты clean create/update, same-file/other staged, unstaged/untracked, linked worktree, lock retry без дубликата, assume-unchanged, UNTR, staged parent и CLI openService nested end-to-end. Несколько итераций ревью устранили lock race, lossy rewrite, false-success retry и parent-state overwrite; финальных блокеров нет. Пройдены gofmt, git diff --check, go test ./..., go test -race ./..., go vet ./..., go build ., Windows/macOS cross-compile и coverage: total 83.9%, gitcommit 76.8%.'
created_at: 2026-12-18T19:56:12.882006742Z
updated_at: 2026-12-18T21:59:58.304059415Z
completed_at: 2026-12-18T21:59:58.304059415Z
deleted_at: null
---

## Наблюдаемое поведение
После `tasking_complete` с включённым Git auto-commit был создан коммит `ce3d0d4`, но `git status --short` показал `MM` для завершённой задачи и автоматически завершённой истории. `git diff HEAD -- <оба файла>` пустой: HEAD и worktree содержат одинаковые canonical Markdown, однако index остался на прежней версии. Для очистки статуса требуется дополнительный `git add`, хотя пользователь не менял index до операции.

## Ожидаемое поведение
Если index до auto-commit не содержал пользовательских изменений для committed paths, после создания коммита index должен быть синхронизирован с новым HEAD по этим путям. Существующие staged/unstaged изменения пользователя и остальные пути должны сохраняться без смешивания и потери.

## Влияние
Чистый до операции репозиторий выглядит изменённым сразу после автоматического коммита. Последующий ручной коммит может случайно зафиксировать обратную версию из устаревшего index либо требует неочевидной дополнительной команды.

## Воспроизведение
1. В Git-проекте с чистыми index/worktree и `git.auto_commit.enabled=true` выполнить `tasking_complete` через MCP.
2. Проверить, что Tasking создал auto-commit.
3. Выполнить `git status --short` и `git diff HEAD -- .tasking/entities/<ID>.md`.
4. Наблюдать статус `MM` при пустом diff между HEAD и worktree.

Нужны regression-тесты для чистого index, пользовательских staged изменений того же файла и других файлов, а также linked worktree.
