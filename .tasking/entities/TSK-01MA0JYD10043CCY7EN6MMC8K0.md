---
schema: 1
id: TSK-01MA0JYD10043CCY7EN6MMC8K0
kind: task
title: Устранить зависание ожидания терминалов ACP на процессах-внуках
priority: 10
parent: STO-01MA0JXYX8H8JYAJ7WDHGSBN4H
created_at: 2026-12-16T23:28:04.1285327Z
updated_at: 2026-12-17T14:15:44.601567467Z
completed_at: 2026-12-17T14:15:44.601567467Z
deleted_at: null
---

PLAN 9 этап 6 «проверка зависания». internal/acpclient/security.go:127-138 создаёт exec.CommandContext без WaitDelay и перенаправляет Stdout/Stderr в буфер. Отмена убивает только прямого потомка; cmd.Wait() в terminal.wait (security.go:390-400) блокируется, пока ВСЕ держатели write-конца pipe не закроются: выживший внук (фоновой процесс, порождённый командой агента) удерживает handle, close(t.done) не выполняется, cancelScope (security.go:265-268) и Close (security.go:298-300) висят на <-terminal.done бесконечно. Этот механизм объясняет флак полного прогона go test ./... (internal/acpclient FAIL 600.486s, goroutines застряли в os/exec writer pipe) при зелёном одиночном прогоне (62-70s). Фикс: command.WaitDelay = 2s (+ опционально kill дерева процессов), идемпотентное закрытие done; регрессионный тест с длительным потомком, порождающим внука, пережитым после cancel и Close. У агентского процесса аналогичный риск закрыт: process.go:100 закрывает read-конец stdout. Полное доказательство в дочернем баге.
