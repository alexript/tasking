---
schema: 1
id: TSK-01MA6Q19TVAFTS586HA7JHK151
kind: task
title: Windows-валидация Git-интеграции (junction и native-прогон)
priority: 10
parent: STO-01MA6Q22BG3JBQTM03A3XFXE1X
created_at: 2026-12-19T08:35:00.059682309Z
updated_at: 2026-12-21T18:11:15.67001Z
completed_at: 2026-12-21T18:11:15.67001Z
reopened_at: null
deleted_at: null
---

Windows-специфичная часть интеграционной матрицы Git-интеграции, выполняется вручную на Windows-машине. Содержит проверку DiscoverWorktree через Windows junction (mklink /J) и запуск теста TestDiscoverWorktreeWindowsJunction на native Windows.

## Что сделать (на Windows)

1. Собрать и запустить на native Windows: `go test ./internal/gitcommit -run '^TestDiscoverWorktreeWindowsJunction$' -v` — тест уже реализован (internal/gitcommit/worktree_windows_test.go, mklink /J, discovery, ResolveResourcePath для отсутствующего/существующего ресурса и реальный коммит через исходный путь).
2. Дополнительно прогнать на Windows стандартные проверки: `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build .`.
3. Зафиксировать результат; при провале junction-дискавери — обновить баг BUG-01MA59D35NSPG6QH3APCWXHGFK (fallback CreateFile + GetFinalPathNameByHandle уже реализован в openRepository/canonicalDirectory).

## Критерий готовности

TestDiscoverWorktreeWindowsJunction зелёный на native Windows; стандартные проверки Windows-сборки проходят; результат с версией ОС записан в result.
