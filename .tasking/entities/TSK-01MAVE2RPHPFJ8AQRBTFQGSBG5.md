---
schema: 1
id: TSK-01MAVE2RPHPFJ8AQRBTFQGSBG5
kind: task
title: Неблокируемость TUI при исполнении логики
priority: 30
parent: STO-01MARJ6FFNYNDGMANQS2RSTRZK
created_at: 2026-12-27T09:42:33.937035495Z
updated_at: 2026-12-27T09:42:33.937035495Z
completed_at: null
reopened_at: null
deleted_at: null
---

TUI не блокируется исполнением логики: оценка не выполняется в UI event loop дольше лимита; бесконечный цикл или зависший вызов в пользовательском исходнике не вешает интерфейс. Часть истории STO-01MARJ6FFNYNDGMANQS2RSTRZK.
