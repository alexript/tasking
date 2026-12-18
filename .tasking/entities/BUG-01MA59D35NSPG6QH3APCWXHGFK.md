---
schema: 1
id: BUG-01MA59D35NSPG6QH3APCWXHGFK
kind: bug
title: 'Windows: DiscoverWorktree не открывает проект через junction'
priority: 0
parent: TSK-01MA4T9XZ1HH4H0XJY62V9B4KE
created_at: 2026-12-18T19:17:31.9576076Z
updated_at: 2026-12-18T19:17:31.9576076Z
completed_at: null
deleted_at: null
---

## Наблюдаемое поведение
Проект был доступен как `C:\Workspace\tasking`, а `git rev-parse --show-toplevel` возвращал канонический путь `D:\Workspace\tasking`. Текущий `tasking.exe --root . doctor` сообщал `valid: true`, но запуск MCP с автоматическими Git-коммитами завершался на `initialize` с EOF. В stderr было: `tasking: discover Git worktree: The system cannot find the path specified.` Запуск того же MCP с `--git-auto-commit=false` работал и позволял выполнять операции.

## Ожидаемое поведение
`DiscoverWorktree` должен прозрачно работать, когда переданный project root является Windows junction или symlink и отличается от канонического Git worktree root. Автоматические коммиты и MCP должны запускаться без ручного выбора между исходным и resolved-путём.

## Область исследования и исправление
Воспроизвести ошибку на уровне `internal/gitcommit.DiscoverWorktree` и определить конкретный вызов, возвращающий `ERROR_PATH_NOT_FOUND`. Проверить согласованность `cleanProjectRoot`, `canonicalDirectory`, `openRepository`, `worktree.Filesystem.Root()` и `pathWithin` при преобразовании junction-пути. Ошибки этапов должны содержать операцию и фактический путь.

Добавить Windows regression-тест с junction к временному репозиторию: discovery, `ResolveResourcePath` и реальный автоматический коммит через исходный путь. Проверить отсутствие регрессий для обычных каталогов, `.git`-файла и linked worktree.
