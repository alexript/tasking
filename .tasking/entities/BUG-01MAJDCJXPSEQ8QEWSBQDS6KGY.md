---
schema: 1
id: BUG-01MAJDCJXPSEQ8QEWSBQDS6KGY
kind: bug
title: TUI не запускается через VHS на Windows arm64
priority: 1000
parent: TSK-01MA4VC5EJEM89M1HAYR5C29CB
created_at: 2026-12-23T21:37:17.2385962Z
updated_at: 2026-12-24T07:24:59.169030655Z
completed_at: null
reopened_at: null
deleted_at: null
---

При перезаписи docs/demo.gif командой vhs docs/demo.tape на windows/arm64 бинарь, собранный из текущего master, завершается сразу после запуска: "tasking: ReadDirectoryChanges: Incorrect function." Все последующие клавиши попадают в bash, демо-проект не создаётся, GIF содержит только shell. Это блокирует обязательную перезапись демонстрации и запуск TUI в окружении VHS/ttyd. Воспроизведение: go build -o ~/bin/tasking . && vhs docs/demo.tape. Ошибка возникает до открытия интерфейса; go test ./... при этом проходит.

Эту задачу принимать в работу только в окружении windows/arm64. В других окружениях эту задачу игнорировать.
