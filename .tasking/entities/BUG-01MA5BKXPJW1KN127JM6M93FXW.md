---
schema: 1
id: BUG-01MA5BKXPJW1KN127JM6M93FXW
kind: bug
title: Git auto-commit оставляет устаревший index после завершения сущности
priority: 0
parent: TSK-01MA4T9Y14GWYF9YPVZ58WQ1FD
created_at: 2026-12-18T19:56:12.882006742Z
updated_at: 2026-12-18T19:56:12.882006742Z
completed_at: null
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
