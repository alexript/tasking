---
schema: 1
id: BUG-01MA5K2KFHE1Z3T5JJ4ZX11W73
kind: bug
title: 'CI: TestReleaseEndToEnd падает на tasking_complete без git identity на раннере'
priority: 0
parent: TSK-01MA5K2AEDQYNZ92A5GR9XNNC6
result: '`TestReleaseEndToEnd` теперь задаёт `user.name` и `user.email` в локальной конфигурации временного Git-репозитория, поэтому MCP/ACP автокоммиты не зависят от HOME раннера. `callReleaseTool` выводит текст первого `mcp.TextContent` при ошибке инструмента. Исправление зафиксировано коммитом `9ca023a` (`test: isolate release git identity`). Целевой сценарий с пустым HOME прошёл. Полные `go test ./...` и `go test -race ./...` прошли с временными HOME/XDG без Git identity; `go vet ./...` и `go build .` также прошли. Обычный прогон в пользовательском окружении подтвердил ранее зарегистрированный BUG-01MA5DM659P06BGZWWTWJ51064 о locale-зависимости CLI-тестов.'
created_at: 2026-12-18T22:06:33.969622497Z
updated_at: 2026-12-18T22:49:45.239637792Z
completed_at: 2026-12-18T22:49:45.239637792Z
reopened_at: null
deleted_at: null
---

**Источник**: лог GitHub CI, шаг `go test ./...`, https://github.com/alexript/tasking (CI on master).

**Лог CI**:
```
Run go test ./...
--- FAIL: TestReleaseEndToEnd (1.91s)
    release_test.go:106: tool tasking_complete returned error: []mcp.Content{(*mcp.TextContent)(0xc000370820)}
FAIL
FAIL	github.com/alexript/tasking/internal/cli	3.546s
ok  	github.com/alexript/tasking/internal/config	0.056s
ok  	github.com/alexript/tasking/internal/domain	0.011s
ok  	github.com/alexript/tasking/internal/gitcommit	0.193s
ok  	github.com/alexript/tasking/internal/l10n	0.026s
ok  	github.com/alexript/tasking/internal/mcpserver	7.838s
ok  	github.com/alexript/tasking/internal/query	0.017s
ok  	github.com/alexript/tasking/internal/service	2.809s
FAIL
Error: Process completed with exit code 1.
```
Остальные пакеты, включая internal/cli, зелёные; падает только release e2e.

**Попытки и доказательство** (2026-12-19, локально):
1. `go test ./internal/cli -run TestReleaseEndToEnd` на машине с настроенной подписью — ok.
2. `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null go test ...` — ok: go-git не читает эти переменные окружения, подпись берётся из HOME (ConfigScoped(gogitconfig.SystemScope), internal/gitcommit/signature.go:12), поэтому этот способ отключения не работает.
3. Воспроизведение сбоя CI локально: `HOME=/tmp/emptyhome GOCACHE=... GOMODCACHE=... go test ./internal/cli -run TestReleaseEndToEnd -count=1` → `--- FAIL: TestReleaseEndToEnd release_test.go:106: tool tasking_complete returned error: []mcp.Content{(*mcp.TextContent)(...)}` — та же строка, что в CI.

**Механика**: MCP-подпроцесс подключает go-git committer (автокоммит включён по умолчанию). При `tasking_complete` автокоммит требует подпись: user.name/user.email отсутствуют на ubuntu-раннере GitHub Actions → ErrAuthorNotConfigured (internal/gitcommit/signature.go:38) → GitCommitError → код ошибки `git_commit_failed` (internal/mcpserver/errors.go:57) → CallToolResult.IsError. Тест падает на release_test.go:106, потому что локально подпись есть, а в CI её нет.

**Влияние**: красный CI на каждом push в master, релизный сквозной сценарий не выполняется.

**Дополнительно**: сам тест скрывает причину — callReleaseTool печатает `%v` среза `[]mcp.Content` (адрес структуры TextContent вместо текста), поэтому из лога CI текст ошибки не извлекаем.
