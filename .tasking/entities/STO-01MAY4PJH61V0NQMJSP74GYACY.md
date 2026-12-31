---
schema: 1
id: STO-01MAY4PJH61V0NQMJSP74GYACY
kind: story
title: Импорт снапшота gomacs в репозиторий
priority: 4000
parent: EPI-01MAY4P9VQF78NPVF5JDMGP8RD
created_at: 2026-12-28T10:56:20.518942331Z
updated_at: 2026-12-31T02:15:56.976588921Z
completed_at: 2026-12-31T02:15:56.976588921Z
reopened_at: null
deleted_at: null
---

Вендорить неизменённый снапшот japanoise/gomacs (последний коммит 2024-04) в internal/gomacs: один коммит «import gomacs 2024-04, unmodified», LICENSE-нотис оригинала в каталоге пакета, без bindata.go/syntax_files; затем переименовать package main → internal/gomacs и восстановить локальную сборку пакета, вырезав dired.go, shell.go, suspend*.go и зависимости termbox-util/configdir/homedir там, где они уйдут вместе с вырезанным кодом.
