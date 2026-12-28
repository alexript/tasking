---
schema: 1
id: TSK-01MAY4Q511M23YNDD593WQP7E8
kind: task
title: Переименовать пакет и вырезать непрофильное
priority: 4000
parent: STO-01MAY4PJH61V0NQMJSP74GYACY
depends_on:
    - TSK-01MAY4Q4JSJXM3SSNG1ZBC4BRQ
created_at: 2026-12-28T10:56:39.457020242Z
updated_at: 2026-12-28T10:57:05.34359507Z
completed_at: null
reopened_at: null
deleted_at: null
---

В internal/gomacs переименовать package main → gomacs; удалить dired.go, shell.go, suspend.go, suspend_posix.go, bindata.go, syntax_files и связанный с ними код; устранить зависимости nsf/termbox-go, japanoise/termbox-util, uinta-labs/configdir, mitchellh/go-homedir, kballard/go-shellquote, zyedidia/highlight; добить сборку пакета go build ./internal/gomacs.
