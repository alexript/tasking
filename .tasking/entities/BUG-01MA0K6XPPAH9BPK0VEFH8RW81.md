---
schema: 1
id: BUG-01MA0K6XPPAH9BPK0VEFH8RW81
kind: bug
title: Отмена prompt висит бесконечно при выживших внуках терминала
priority: 10
parent: TSK-01MA0JYD10043CCY7EN6MMC8K0
created_at: 2026-12-16T23:32:43.3509851Z
updated_at: 2026-12-17T07:32:37.263902497Z
completed_at: 2026-12-17T07:32:37.263902497Z
deleted_at: null
---

security.go:127-138 exec.CommandContext без WaitDelay, Stdout/Stderr в буфер; terminal.wait (security.go:390-400) блокируется в копирующих goroutine exec, пока ВСЕ держатели write-конца pipe не закроются; выживший внук удерживает handle → close(t.done) не выполняется → cancelScope (security.go:265-268) и Close (security.go:298-300) висят на <-terminal.done бесконечно. Подтверждение: флак полного прогона go test ./... (internal/acpclient FAIL 600.486s, goroutines застряли в os/exec writer pipe) при зелёном одиночном прогоне (62-70s). Воспроизведение: агент запускает команду, порождающую отсоединённый фоновой процесс, затем Cancel prompt / Close сессии.
