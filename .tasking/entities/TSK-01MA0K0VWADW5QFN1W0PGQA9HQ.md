---
schema: 1
id: TSK-01MA0K0VWADW5QFN1W0PGQA9HQ
kind: task
title: Переподписывать watcher при пересоздании entities
priority: 30
parent: STO-01MA0JRGQVQNH48FJ1YBSAMB46
created_at: 2026-12-16T23:29:24.8749474Z
updated_at: 2026-12-17T09:20:52.928286008Z
completed_at: 2026-12-17T09:20:52.928286008Z
deleted_at: null
---

internal/storage/watch.go:40-44: каталог entities добавляется в fsnotify один раз; при внешнем удалении/пересоздании .tasking/entities подписка умирает без пересоздания, события теряются до перезапуска. Добавить обработку fsnotify.Remove на наблюдаемый каталог (переподписка) или периодическую проверку существования, тест на пересоздание каталога.
