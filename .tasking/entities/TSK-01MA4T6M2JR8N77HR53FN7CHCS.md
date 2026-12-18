---
schema: 1
id: TSK-01MA4T6M2JR8N77HR53FN7CHCS
kind: task
title: Обнаружение worktree и политика путей
priority: 0
parent: STO-01MA4T5D458B7N52ZSZKFSDT3A
result: В `internal/gitcommit/worktree.go` добавлены `DiscoverWorktree` и политика `ResolveResourcePath(s)`. Discovery идёт вверх от project root через go-git с поддержкой `.git` directory/file, вложенных проектов, submodule-раскладки и linked worktree (`commondir`); bare repository и отсутствие Git возвращают отдельные typed errors. Resource paths проверяются как clean slash-relative пути, запрещены absolute/`..`/backslash/`.git`, symlink resolution выполняется также для ещё не созданных файлов через ближайший существующий родительский каталог; escape из project/worktree и каталоги дают `conflict` с причиной. Валидные пути возвращаются относительно корня worktree. Новые ignored-файлы получают `skipped`, уже отслеживаемые остаются доступны для изменения; учитываются system/global excludes, `info/exclude`, корневой и вложенные `.gitignore`, включая negation. Тесты покрывают nested project, `.git` file, linked worktree, bare/no-Git, внутренние и escaping symlinks, tracked/ignored/info-exclude и порядок batch-результатов. Пройдены `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`; общее покрытие 84.3%, `internal/gitcommit` 78.9%.
created_at: 2026-12-18T14:51:51.250503752Z
updated_at: 2026-12-18T16:24:42.165782662Z
completed_at: 2026-12-18T16:24:42.165782662Z
deleted_at: null
---

Реализовать discovery от project root вверх для `.git` directory/file, вложенного проекта, submodule и linked worktree; bare repository и отсутствие Git обрабатывать явно. Все resource paths переводить в slash-relative пути worktree с запретом `..`, absolute и symlink escape; игнорируемые файлы не включать незаметно, а возвращать понятный skipped/conflict статус.
